package extsubs

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ErrFormat means a subtitle cannot be served in the asked format.
var ErrFormat = errors.New("subtitle format is not supported")

// Cue is one line of dialogue.
type Cue struct {
	Start, End time.Duration
	Text       string
}

var (
	reTiming  = regexp.MustCompile(`((?:\d+:)?\d{1,2}:\d{1,2}[.,]\d{1,3})\s*-->\s*((?:\d+:)?\d{1,2}:\d{1,2}[.,]\d{1,3})`)
	reASSTags = regexp.MustCompile(`\{[^}]*\}`)
)

// Format folds the names clients use for one subtitle format. Empty means unknown.
func Format(name string) string {
	switch strings.ToLower(strings.TrimPrefix(name, ".")) {
	case "srt", "subrip":
		return "srt"
	case "vtt", "webvtt":
		return "vtt"
	case "ass", "ssa":
		return "ass"
	case "js", "json":
		return "json"
	}
	return ""
}

// ContentType is the MIME type of a format returned by Format.
func ContentType(format string) string {
	switch format {
	case "srt":
		return "application/x-subrip; charset=utf-8"
	case "vtt":
		return "text/vtt; charset=utf-8"
	case "ass":
		return "text/x-ssa; charset=utf-8"
	default:
		return "application/json; charset=utf-8"
	}
}

// Convert rewrites a subtitle in another format. from and to are results of Format. Everything
// before start is dropped and the rest is moved so that start becomes zero. A file that needs no
// change is returned as it is, which keeps the styling of ASS.
func Convert(text, from, to string, start time.Duration) (string, error) {
	if from == to && start <= 0 {
		return text, nil
	}
	cues := shift(parse(text, from), start)
	switch to {
	case "srt":
		return writeSRT(cues), nil
	case "vtt":
		return writeVTT(cues), nil
	case "json":
		return writeJSON(cues)
	}
	return "", ErrFormat
}

func shift(cues []Cue, start time.Duration) []Cue {
	if start <= 0 {
		return cues
	}
	var out []Cue
	for _, c := range cues {
		if c.End <= start {
			continue
		}
		c.Start, c.End = max(c.Start-start, 0), c.End-start
		out = append(out, c)
	}
	return out
}

func parse(text, format string) []Cue {
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	if format == "ass" {
		return parseASS(text)
	}
	return parseTimed(text)
}

// parseTimed reads SRT and WebVTT. Both put a timing line above the text and a blank line below.
func parseTimed(text string) []Cue {
	var out []Cue
	var current *Cue
	var body []string
	flush := func() {
		if current != nil && len(body) > 0 {
			current.Text = strings.Join(body, "\n")
			out = append(out, *current)
		}
		current, body = nil, nil
	}
	for _, line := range strings.Split(text, "\n") {
		if m := reTiming.FindStringSubmatch(line); m != nil {
			flush()
			current = &Cue{Start: parseClock(m[1]), End: parseClock(m[2])}
			continue
		}
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		if current != nil {
			body = append(body, line)
		}
	}
	flush()
	return out
}

func parseASS(text string) []Cue {
	// The order most files use. A Format line in the events section replaces it.
	start, end, body := 1, 2, 9
	inEvents := false
	var out []Cue
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			inEvents = strings.EqualFold(line, "[Events]")
			continue
		}
		if !inEvents {
			continue
		}
		if spec, ok := strings.CutPrefix(line, "Format:"); ok {
			for i, name := range strings.Split(spec, ",") {
				switch strings.ToLower(strings.TrimSpace(name)) {
				case "start":
					start = i
				case "end":
					end = i
				case "text":
					body = i
				}
			}
			continue
		}
		spec, ok := strings.CutPrefix(line, "Dialogue:")
		if !ok {
			continue
		}
		fields := strings.SplitN(spec, ",", body+1)
		if len(fields) <= max(start, end, body) {
			continue
		}
		said := reASSTags.ReplaceAllString(fields[body], "")
		said = strings.TrimSpace(strings.NewReplacer(`\N`, "\n", `\n`, "\n", `\h`, " ").Replace(said))
		if said == "" {
			continue
		}
		out = append(out, Cue{
			Start: parseClock(strings.TrimSpace(fields[start])), End: parseClock(strings.TrimSpace(fields[end])), Text: said,
		})
	}
	return out
}

// parseClock reads h:mm:ss.fff, where the hours may be missing and the fraction has 1 to 3 digits.
func parseClock(s string) time.Duration {
	whole, frac, _ := strings.Cut(strings.ReplaceAll(s, ",", "."), ".")
	seconds := 0
	for _, part := range strings.Split(whole, ":") {
		n, _ := strconv.Atoi(part)
		seconds = seconds*60 + n
	}
	millis, _ := strconv.Atoi((frac + "000")[:3])
	return time.Duration(seconds)*time.Second + time.Duration(millis)*time.Millisecond
}

func clock(d time.Duration, separator string) string {
	ms := d.Milliseconds()
	return fmt.Sprintf("%02d:%02d:%02d%s%03d", ms/3_600_000, ms/60_000%60, ms/1000%60, separator, ms%1000)
}

func writeSRT(cues []Cue) string {
	var b strings.Builder
	for i, c := range cues {
		fmt.Fprintf(&b, "%d\n%s --> %s\n%s\n\n", i+1, clock(c.Start, ","), clock(c.End, ","), c.Text)
	}
	return b.String()
}

func writeVTT(cues []Cue) string {
	var b strings.Builder
	b.WriteString("WEBVTT\n\n")
	for _, c := range cues {
		fmt.Fprintf(&b, "%s --> %s\n%s\n\n", clock(c.Start, "."), clock(c.End, "."), c.Text)
	}
	return b.String()
}

// writeJSON writes the track format of Jellyfin's web player. One tick is 100 nanoseconds.
func writeJSON(cues []Cue) (string, error) {
	type event struct {
		ID    string `json:"Id"`
		Text  string `json:"Text"`
		Start int64  `json:"StartPositionTicks"`
		End   int64  `json:"EndPositionTicks"`
	}
	events := make([]event, len(cues))
	for i, c := range cues {
		events[i] = event{ID: strconv.Itoa(i + 1), Text: c.Text, Start: int64(c.Start / 100), End: int64(c.End / 100)}
	}
	raw, err := json.Marshal(map[string]any{"TrackEvents": events})
	return string(raw), err
}
