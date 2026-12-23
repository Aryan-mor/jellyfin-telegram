package main

import "testing"

func TestMirrorIndexTags(t *testing.T) {
	cases := []struct {
		in   []string
		want string
	}{
		{[]string{"movie"}, "direct-file,movie"},
		{[]string{"series"}, "direct-file,series"},
		{[]string{"movie", "series"}, "direct-file,movie,series"},
		{[]string{"video"}, ""},
		{[]string{"movie", "video"}, "direct-file,movie"},
		{[]string{"music"}, "music"},
		{nil, ""},
	}
	for _, c := range cases {
		if got := joinTags(mirrorIndexTags(c.in)); got != c.want {
			t.Errorf("%v: got %q want %q", c.in, got, c.want)
		}
	}
}
func TestIntroducedRoundTrip(t *testing.T) {
	raw := formatIntroduced(map[string]string{"b": "news", "a": "direct-file,movie"})
	back := parseIntroduced(raw)
	if back["a"] != "direct-file,movie" || back["b"] != "news" {
		t.Fatalf("%q %+v", raw, back)
	}
}

func joinTags(tags []string) string {
	out := ""
	for i, t := range tags {
		if i > 0 {
			out += ","
		}
		out += t
	}
	return out
}
