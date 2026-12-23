package naming

import "testing"

func TestParseRef(t *testing.T) {
	cases := map[string]Ref{
		"603":                                  {TMDB: 603},
		" #603 ":                               {TMDB: 603},
		"۶۰۳":                                  {TMDB: 603},
		"tmdb 603":                             {TMDB: 603},
		"tmdbid=603":                           {TMDB: 603},
		"[tmdbid-603]":                         {TMDB: 603},
		"movie 603":                            {TMDB: 603, Movie: true},
		"tv 1399":                              {TMDB: 1399, Series: true},
		"1399 S01E02":                          {TMDB: 1399, Series: true, Season: 1, Episode: 2},
		"tmdb 1399 s1 e2":                      {TMDB: 1399, Series: true, Season: 1, Episode: 2},
		"S00E05":                               {Series: true, Season: 0, Episode: 5},
		"2x07":                                 {Series: true, Season: 2, Episode: 7},
		"https://www.themoviedb.org/movie/603": {TMDB: 603, Movie: true},
		"https://www.themoviedb.org/movie/603-the-matrix?language=fa":           {TMDB: 603, Movie: true},
		"https://www.themoviedb.org/tv/1399-game-of-thrones/season/1/episode/2": {TMDB: 1399, Series: true, Season: 1, Episode: 2},
		"https://www.themoviedb.org/tv/1399-game-of-thrones\nS03E09":            {TMDB: 1399, Series: true, Season: 3, Episode: 9},
		"hello":                 {},
		"The.Matrix.1999.1080p": {},
		"":                      {},
	}
	for text, want := range cases {
		if got := ParseRef(text); got != want {
			t.Errorf("ParseRef(%q) = %+v, want %+v", text, got, want)
		}
	}
}

func TestRefCaptionIsReadBack(t *testing.T) {
	cases := []struct {
		file, title, label string
		year               int
		ref                Ref
	}{
		{"wrong.name.2001.S05E05.mkv", "The Matrix", "1080p", 1999, Ref{TMDB: 603, Movie: true}},
		{"video.mp4", "Game of Thrones", "720p", 2011, Ref{TMDB: 1399, Series: true, Season: 1, Episode: 2}},
		{"Some.Other.Show.S09E09.mkv", "Game of Thrones", "", 2011, Ref{TMDB: 1399, Series: true, Season: 3, Episode: 10}},
		{"extras.mkv", "Game of Thrones", "", 2011, Ref{TMDB: 1399, Series: true, Season: 0, Episode: 5}},
	}
	for _, c := range cases {
		p := Parse(c.file, RefCaption(c.title, c.year, c.ref, c.label))
		if p.TMDBID != c.ref.TMDB || p.Episode != c.ref.Series || p.Season != c.ref.Season || p.Number != c.ref.Episode ||
			p.Title != c.title || p.Year != c.year || p.Label != c.label {
			t.Errorf("%s: read back %+v, want %+v", c.file, p, c)
		}
	}
}

func TestHomeCaptionAndTitle(t *testing.T) {
	cap := HomeCaption("Summer Trip 2025")
	if got := HomeTitle(cap); got != "Summer Trip 2025" {
		t.Fatalf("HomeTitle(%q) = %q", cap, got)
	}
	if got := Section("VID_001.mp4", cap, "video/mp4"); got != SectionVideo {
		t.Errorf("Section with year in home title = %q, want %q", got, SectionVideo)
	}
	if got := Section("VID_002.mp4", HomeCaption("Clip S01E01"), "video/mp4"); got != SectionVideo {
		t.Errorf("Section with episode in home title = %q, want %q", got, SectionVideo)
	}
	if got := HomeTitle("#homemade cake"); got != "" {
		t.Errorf("HomeTitle(#homemade) = %q, want empty", got)
	}
}

func TestParseSeasonEpisode(t *testing.T) {
	cases := []struct {
		in     string
		s, e   int
		wantOK bool
	}{
		{"S01E03", 1, 3, true},
		{"s2 e12", 2, 12, true},
		{"1x05", 1, 5, true},
		{"1 3", 1, 3, true},
		{"2-10", 2, 10, true},
		{"۱ ۳", 1, 3, true},
		{"not an episode", 0, 0, false},
		{"1 0", 0, 0, false},
	}
	for _, tc := range cases {
		s, e, ok := ParseSeasonEpisode(tc.in)
		if ok != tc.wantOK || s != tc.s || e != tc.e {
			t.Errorf("ParseSeasonEpisode(%q) = (%d, %d, %v), want (%d, %d, %v)", tc.in, s, e, ok, tc.s, tc.e, tc.wantOK)
		}
	}
}
