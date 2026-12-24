package botinbox

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/Aryan-mor/kino/internal/media"
	"github.com/Aryan-mor/kino/internal/naming"
	"github.com/Aryan-mor/kino/internal/tgpool"
	"github.com/Aryan-mor/kino/internal/tmdb"
)

type fakeSearcher struct {
	queries []string
	page    tmdb.Page
	err     error
}

func (f *fakeSearcher) Search(_ context.Context, query string, _ tmdb.View) (tmdb.Page, error) {
	f.queries = append(f.queries, query)
	if f.err != nil {
		return tmdb.Page{}, f.err
	}
	return f.page, nil
}

func TestInlineSearchFormatsTMDBResults(t *testing.T) {
	k := newTalk(t)
	searcher := &fakeSearcher{
		page: tmdb.Page{
			Results: []tmdb.Entry{
				{
					ID: 27205, Kind: tmdb.KindMovie, Title: "Inception",
					ReleaseDate: "2010-07-15", Poster: "/poster1.jpg",
					Overview: "A thief who steals corporate secrets through dream-sharing technology.",
				},
				{
					ID: 1396, Kind: tmdb.KindTV, Name: "Breaking Bad",
					FirstAirDate: "2008-01-20", Poster: "/poster2.jpg",
					Overview: "A chemistry teacher diagnosed with cancer turns to manufacturing meth.",
				},
			},
		},
	}
	k.s.Search = searcher

	// Short query (< 2 runes) answers empty without hitting TMDB.
	k.s.handle(t.Context(), tgpool.Private{BotID: botID, UserID: person, InlineQueryID: 10, InlineQuery: "a"})
	if len(searcher.queries) != 0 || len(k.bot.inlined) != 1 || len(k.bot.inlined[0]) != 0 {
		t.Fatalf("short query: queries=%v inlined=%+v", searcher.queries, k.bot.inlined)
	}

	// Normal query returns formatted movie & series results.
	k.s.handle(t.Context(), tgpool.Private{BotID: botID, UserID: person, InlineQueryID: 11, InlineQuery: "inception"})
	if k.bot.inlineID != 11 || len(k.bot.inlined) != 2 || len(k.bot.inlined[1]) != 2 {
		t.Fatalf("inline results: id=%d inlined=%+v", k.bot.inlineID, k.bot.inlined)
	}
	mov, tv := k.bot.inlined[1][0], k.bot.inlined[1][1]
	if mov.ID != "movie:27205" || mov.Title != "Inception (2010) · Movie" || mov.ThumbURL != tmdbPosterBase+"/poster1.jpg" {
		t.Errorf("movie result = %+v", mov)
	}
	if !strings.Contains(mov.MessageText, "https://www.themoviedb.org/movie/27205") {
		t.Errorf("movie message text = %q", mov.MessageText)
	}
	if tv.ID != "tv:1396" || tv.Title != "Breaking Bad (2008) · Series" || !strings.Contains(tv.MessageText, "https://www.themoviedb.org/tv/1396") {
		t.Errorf("tv result = %+v", tv)
	}
}

func TestInlineMovieFlowConfirmAndIndex(t *testing.T) {
	k := newTalk(t)
	k.s.Search = &fakeSearcher{}
	k.video(1, "Inception.2010.1080p.BluRay.mkv", "")

	asked := k.bot.last()
	if len(asked.buttons) != 2 || asked.buttons[0].SwitchInline == nil || *asked.buttons[0].SwitchInline != "Inception" {
		t.Fatalf("expected SwitchInline prefilled with Inception, got %+v", asked.buttons)
	}

	// User picks Inception from inline search results.
	k.s.handle(t.Context(), tgpool.Private{
		BotID: botID, UserID: person, MessageID: 50, ViaBot: true,
		Text: "🎬 Inception (2010)\nhttps://www.themoviedb.org/movie/603",
	})
	if len(k.queued()) != 0 {
		t.Fatalf("should wait for confirmation before indexing")
	}
	conf := k.bot.last()
	if !strings.Contains(conf.text, "The Matrix (2000)") || !strings.Contains(conf.text, "TMDB: 603") || len(conf.buttons) != 2 {
		t.Fatalf("unexpected confirmation: %+v", conf)
	}
	if conf.buttons[0].Text != confirmIndexText || conf.buttons[1].Text != searchAgainText || conf.buttons[1].SwitchInline == nil {
		t.Fatalf("unexpected confirmation buttons: %+v", conf.buttons)
	}

	// User clicks Confirm & Index.
	k.s.handle(t.Context(), tgpool.Private{
		BotID: botID, UserID: person, MessageID: 51, QueryID: 99, Button: conf.buttons[0].Data,
	})
	k.wantOne(1, "The Matrix", naming.Ref{TMDB: 603, Movie: true})
	if !slices.Contains(k.bot.cleared, 51) {
		t.Fatalf("confirm should clear its buttons, cleared = %v", k.bot.cleared)
	}
}

func TestInlineNewPickClearsTheOldSearchButtons(t *testing.T) {
	k := newTalk(t)
	k.s.Search = &fakeSearcher{}
	k.video(1, "Inception.2010.1080p.BluRay.mkv", "")
	asked := sentID(len(k.bot.sent))
	pick := func(messageID int) {
		k.s.handle(t.Context(), tgpool.Private{
			BotID: botID, UserID: person, MessageID: messageID, ViaBot: true,
			Text: "🎬 Inception (2010)\nhttps://www.themoviedb.org/movie/603",
		})
	}

	pick(50)
	first := sentID(len(k.bot.sent))
	pick(52)

	if want := []int{asked, first}; !slices.Equal(k.bot.cleared, want) {
		t.Fatalf("cleared = %v, want %v", k.bot.cleared, want)
	}
}

func TestInlineSeriesWithEpisodeInFilename(t *testing.T) {
	k := newTalk(t)
	k.s.Search = &fakeSearcher{}
	k.video(2, "Game.of.Thrones.S01E03.1080p.mkv", "")

	k.s.handle(t.Context(), tgpool.Private{
		BotID: botID, UserID: person, MessageID: 60, ViaBot: true,
		Text: "📺 Thrones (2000)\nhttps://www.themoviedb.org/tv/1399",
	})
	if len(k.queued()) != 0 {
		t.Fatalf("should wait for confirmation before indexing")
	}
	conf := k.bot.last()
	if !strings.Contains(conf.text, "S01E03") || len(conf.buttons) != 3 {
		t.Fatalf("expected S01E03 confirmation with 3 buttons, got %+v", conf)
	}
	if conf.buttons[0].Text != confirmIndexText || conf.buttons[1].Text != changeSEText || conf.buttons[2].Text != searchAgainText {
		t.Fatalf("unexpected buttons: %+v", conf.buttons)
	}

	k.s.handle(t.Context(), tgpool.Private{
		BotID: botID, UserID: person, MessageID: 61, QueryID: 100, Button: conf.buttons[0].Data,
	})
	k.wantOne(2, "Thrones", naming.Ref{TMDB: 1399, Series: true, Season: 1, Episode: 3})
}

func TestInlineSeriesWithoutEpisodePromptsThenConfirms(t *testing.T) {
	k := newTalk(t)
	k.s.Search = &fakeSearcher{}
	k.video(3, "VID_20250101.mp4", "")

	// Generic filename should prefill empty inline query.
	asked := k.bot.last()
	if asked.buttons[0].SwitchInline == nil || *asked.buttons[0].SwitchInline != "" {
		t.Fatalf("generic filename should have empty SwitchInline query, got %+v", asked.buttons[0])
	}

	// User picks a series from inline search.
	k.s.handle(t.Context(), tgpool.Private{
		BotID: botID, UserID: person, MessageID: 70, ViaBot: true,
		Text: "📺 Thrones (2000)\nhttps://www.themoviedb.org/tv/1399",
	})
	prompt := k.bot.last()
	if !strings.Contains(prompt.text, "Which episode") {
		t.Fatalf("expected S/E prompt, got %+v", prompt)
	}

	// User replies "1 3" (without S/E prefix).
	k.text(0, "1 3")
	conf := k.bot.last()
	if !strings.Contains(conf.text, "S01E03") || len(conf.buttons) != 3 {
		t.Fatalf("expected confirmation for S01E03, got %+v", conf)
	}

	// User clicks Change S/E.
	k.s.handle(t.Context(), tgpool.Private{
		BotID: botID, UserID: person, MessageID: 72, QueryID: 101, Button: conf.buttons[1].Data,
	})
	if !strings.Contains(k.bot.last().text, "Which episode") {
		t.Fatalf("expected S/E prompt after Change S/E, got %+v", k.bot.last())
	}

	// User replies with Persian digits "۲ ۵".
	k.text(0, "۲ ۵")
	conf2 := k.bot.last()
	if !strings.Contains(conf2.text, "S02E05") {
		t.Fatalf("expected S02E05 confirmation, got %+v", conf2)
	}

	// Confirm and index.
	k.s.handle(t.Context(), tgpool.Private{
		BotID: botID, UserID: person, MessageID: 74, QueryID: 102, Button: conf2.buttons[0].Data,
	})
	k.wantOne(3, "Thrones", naming.Ref{TMDB: 1399, Series: true, Season: 2, Episode: 5})
}

func TestGuessQuery(t *testing.T) {
	cases := []struct {
		file string
		want string
	}{
		{"Inception.2010.1080p.mkv", "Inception"},
		{"VID_20250101.mp4", ""},
		{"video_12345.mp4", ""},
		{"123456.mkv", ""},
	}
	for _, tc := range cases {
		if got := guessQuery(media.File{FileName: tc.file}); got != tc.want {
			t.Errorf("guessQuery(%q) = %q, want %q", tc.file, got, tc.want)
		}
	}
}
