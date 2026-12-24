package backup

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

const (
	// partSize keeps every message under the 50 MB that a bot may send over the Bot API.
	partSize = 49_000_000

	stamp = "20060102-150405"
)

// A whole backup is kino-backup-<time>.tar.gz. Parts add the count and .001, .002 and so on, which
// is how 7-Zip names the volumes it joins by itself.
var reName = regexp.MustCompile(`^kino-backup-(\d{8}-\d{6})(?:\.tar\.gz|-(\d+)parts\.tar\.gz\.(\d{3}))$`)

func partName(at time.Time, part, total int) string {
	base := "kino-backup-" + at.UTC().Format(stamp)
	if total == 1 {
		return base + ".tar.gz"
	}
	return fmt.Sprintf("%s-%dparts.tar.gz.%03d", base, total, part)
}

// parseName reads a file name that partName made.
func parseName(name string) (at time.Time, part, total int, ok bool) {
	m := reName.FindStringSubmatch(name)
	if m == nil {
		return time.Time{}, 0, 0, false
	}
	at, err := time.Parse(stamp, m[1])
	if err != nil {
		return time.Time{}, 0, 0, false
	}
	if m[2] == "" {
		return at, 1, 1, true
	}
	total, _ = strconv.Atoi(m[2])
	part, _ = strconv.Atoi(m[3])
	return at, part, total, part >= 1 && part <= total
}

func caption(at time.Time, part, total int) string {
	text := "Kino backup, " + at.Format("2006-01-02")
	if total > 1 {
		text += fmt.Sprintf(", part %d of %d", part, total)
	}
	return text + ". Kino restores it by itself on a new computer. Everyone in this channel can open it."
}

func split(data []byte, size int) [][]byte {
	var out [][]byte
	for len(data) > size {
		out, data = append(out, data[:size]), data[size:]
	}
	return append(out, data)
}
