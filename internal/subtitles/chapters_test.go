package subtitles

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

func chapterAtom(title string, start, end time.Duration, more ...[]byte) []byte {
	body := mkUint("91", uint64(start))
	if end > 0 {
		body = concat(body, mkUint("92", uint64(end)))
	}
	return mkEl("B6", concat(body, mkEl("80", mkEl("85", []byte(title))), concat(more...)))
}

// chapterFile puts the chapters before the video, or behind it with an index that points there.
func chapterFile(chapters []byte, atEnd bool) []byte {
	info := mkEl("1549A966", mkEl("2AD7B1", []byte{0x0F, 0x42, 0x40}))
	cluster := mkEl("1F43B675", make([]byte, 4096))
	body := concat(info, chapters, cluster)
	if atEnd {
		seek := func(at uint64) []byte {
			return mkEl("114D9B74", mkEl("4DBB", concat(mkEl("53AB", chaptersID), fixed4("53AC", at))))
		}
		head := len(seek(0))
		body = concat(seek(uint64(head+len(info)+len(cluster))), info, cluster, chapters)
	}
	return concat(mkEl("1A45DFA3", mkEl("4282", []byte("matroska"))), mkEl("18538067", body))
}

func TestReadChapters(t *testing.T) {
	hidden := mkUint("98", 1)
	ordered := mkEl("45B9", concat(mkUint("45DD", 1), chapterAtom("Wrong", 0, time.Second)))
	edition := mkEl("45B9", concat(mkUint("45DB", 1),
		chapterAtom("Part A", 90*time.Second, 0), chapterAtom("Opening", 0, 90*time.Second),
		chapterAtom("Secret", time.Second, 0, hidden)))
	want := []Chapter{{Title: "Opening", End: 90 * time.Second}, {Title: "Part A", Start: 90 * time.Second}}
	for name, atEnd := range map[string]bool{"before the video": false, "behind the video": true} {
		t.Run(name, func(t *testing.T) {
			file := chapterFile(mkEl("1043A770", concat(ordered, edition)), atEnd)
			tr := &traced{b: file}
			got, err := ReadChapters(context.Background(), tr, int64(len(file)))
			if err != nil || !slices.Equal(got, want) {
				t.Errorf("chapters = %+v, %v", got, err)
			}
			for _, read := range tr.reads {
				if read[1] >= 4096 {
					t.Errorf("the video was read: %v", read)
				}
			}
		})
	}
}

func TestReadChaptersOfOtherFiles(t *testing.T) {
	plain := chapterFile(nil, false)
	if got, err := ReadChapters(context.Background(), &traced{b: plain}, int64(len(plain))); err != nil || got != nil {
		t.Errorf("a file without chapters gave %+v, %v", got, err)
	}
	mp4, _, _ := sampleMP4(t)
	if _, err := ReadChapters(context.Background(), &traced{b: mp4}, int64(len(mp4))); !errors.Is(err, ErrSparseUnsupported) {
		t.Errorf("an mp4 gave %v", err)
	}
}
