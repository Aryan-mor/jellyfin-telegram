package naming

import (
	"regexp"
	"strconv"
	"strings"
)

// Ref is a title a person points at by its TMDB id.
type Ref struct {
	TMDB int
	// Movie and Series say which kind it is. Both are false when only a number was written.
	Movie, Series bool
	// Season and Episode are zero when they were not written. Season 0 holds the specials, so
	// Episode is the one that tells whether an episode was named.
	Season, Episode int
}

var (
	reRefID = regexp.MustCompile(`(?i)^\W*(?:(movie|film|tv|series|show)\b\W*)?(?:tmdb(?:id)?\b?\W*)?(?:(movie|film|tv|series|show)\b\W*)?(\d{1,9})\W*$`)
	// reRefEpisode is an episode as people type it: S01E02, s1 e2, 1x02.
	reRefEpisode = regexp.MustCompile(`(?i)\b(?:S(\d{1,2})[\s._-]*E(\d{1,4})|(\d{1,2})x(\d{1,4}))\b`)
	// reSeasonEpisodePair is a bare season and episode pair like "1 3", "1-3", "1/3", "1, 3".
	reSeasonEpisodePair = regexp.MustCompile(`^\s*(\d{1,2})\s*[\s,:/-]+\s*(\d{1,4})\s*$`)
)

// ParseRef reads a TMDB link or number, with or without an episode, from a short message. Text that
// is neither gives an empty Ref.
func ParseRef(text string) Ref {
	text = faDigits.Replace(text)
	var ref Ref
	if m := reRefEpisode.FindStringSubmatch(text); m != nil {
		ref.Season, _ = strconv.Atoi(m[1] + m[3])
		ref.Episode, _ = strconv.Atoi(m[2] + m[4])
		ref.Series = true
	}
	if page := tmdbPage(text); page.ok {
		ref.TMDB, ref.Movie, ref.Series = page.id, page.movie, page.tv
		if page.episode > 0 {
			ref.Season, ref.Episode = page.season, page.episode
		}
		if page.movie {
			ref.Season, ref.Episode = 0, 0
		}
		return ref
	}
	m := reRefID.FindStringSubmatch(strings.TrimSpace(reRefEpisode.ReplaceAllString(text, " ")))
	if m == nil {
		return ref
	}
	ref.TMDB, _ = strconv.Atoi(m[3])
	switch strings.ToLower(m[1] + m[2]) {
	case "movie", "film":
		ref.Movie, ref.Series, ref.Season, ref.Episode = true, false, 0, 0
	case "tv", "series", "show":
		ref.Series = true
	}
	return ref
}

// ParseSeasonEpisode parses an episode reply such as "S01E03", "s1 e3", "1x03", or "1 3".
func ParseSeasonEpisode(text string) (season, episode int, ok bool) {
	text = strings.TrimSpace(faDigits.Replace(text))
	if text == "" {
		return 0, 0, false
	}
	if m := reRefEpisode.FindStringSubmatch(text); m != nil {
		s, _ := strconv.Atoi(m[1] + m[3])
		e, _ := strconv.Atoi(m[2] + m[4])
		if e > 0 {
			return s, e, true
		}
	}
	if m := reSeasonEpisodePair.FindStringSubmatch(text); m != nil {
		s, _ := strconv.Atoi(m[1])
		e, _ := strconv.Atoi(m[2])
		if e > 0 {
			return s, e, true
		}
	}
	return 0, 0, false
}

// RefCaption is the caption that makes Parse read exactly this title: a name, the episode and the
// TMDB page. label is a picture size such as 1080p, or empty.
func RefCaption(title string, year int, ref Ref, label string) string {
	head := strings.TrimSpace(title)
	if year > 0 {
		head += " (" + strconv.Itoa(year) + ")"
	}
	lines := []string{head}
	page := "https://www.themoviedb.org/movie/" + strconv.Itoa(ref.TMDB)
	if ref.Series {
		s, e := strconv.Itoa(ref.Season), strconv.Itoa(ref.Episode)
		lines = append(lines, "S"+pad2(s)+"E"+pad2(e))
		page = "https://www.themoviedb.org/tv/" + strconv.Itoa(ref.TMDB) + "/season/" + s + "/episode/" + e
	}
	if label != "" {
		lines = append(lines, label)
	}
	return strings.Join(append(lines, page), "\n")
}

func pad2(n string) string {
	if len(n) < 2 {
		return "0" + n
	}
	return n
}

const homeCaptionPrefix = "#home\n"

// HomeCaption marks a personal video post in the channel with its display name.
func HomeCaption(title string) string {
	title = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(title, "\r", " "), "\n", " "))
	if title == "" {
		title = "Home Video"
	}
	return homeCaptionPrefix + title
}

// HomeTitle returns the display name of a personal video caption, or empty when the post is not a
// personal video.
func HomeTitle(caption string) string {
	rest, ok := strings.CutPrefix(strings.TrimSpace(caption), "#home")
	if !ok {
		return ""
	}
	if rest != "" && rest[0] != '\n' && rest[0] != '\r' && rest[0] != ' ' {
		return ""
	}
	return strings.TrimSpace(rest)
}
