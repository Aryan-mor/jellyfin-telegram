package botinbox

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Aryan-mor/kino/internal/media"
	"github.com/Aryan-mor/kino/internal/naming"
	"github.com/Aryan-mor/kino/internal/tgpool"
	"github.com/Aryan-mor/kino/internal/tmdb"
)

const (
	inlineTimeout    = 15 * time.Second
	inlineMaxResults = 20
	inlineCacheSec   = 30
	tmdbPosterBase   = "https://image.tmdb.org/t/p/w185"
)

// Searcher looks up films and series on TMDB by title for inline search.
type Searcher interface {
	Search(ctx context.Context, query string, v tmdb.View) (tmdb.Page, error)
}

var reGenericTitle = regexp.MustCompile("(?i)^(?:vid|img|mov|pxl|dsc|video|file|document|clip|recording|whatsapp|telegram)?[\\s._-]*\\d*$")

// handleInline answers a Telegram inline query (@bot <query>) with TMDB multi-search results.
func (s *Service) handleInline(ctx context.Context, m tgpool.Private) {
	if s.Allowed == nil || !s.Allowed(m.UserID, m.Username) {
		return
	}
	query := strings.TrimSpace(m.InlineQuery)
	if s.Search == nil || utf8.RuneCountInString(query) < 2 {
		if err := s.Bot.AnswerInline(ctx, m.BotID, m.InlineQueryID, nil, 5); err != nil {
			s.Log.Debug("cannot answer empty inline query", "bot", m.BotID, "err", err)
		}
		return
	}
	page, err := s.Search.Search(ctx, query, tmdb.View{Page: 1})
	if err != nil {
		s.Log.Warn("TMDB inline search failed", "bot", m.BotID, "query", query, "err", err)
		_ = s.Bot.AnswerInline(ctx, m.BotID, m.InlineQueryID, nil, 5)
		return
	}
	results := formatInlineResults(page.Results)
	if err := s.Bot.AnswerInline(ctx, m.BotID, m.InlineQueryID, results, inlineCacheSec); err != nil {
		s.Log.Warn("cannot answer inline query", "bot", m.BotID, "err", err)
	}
}

func formatInlineResults(entries []tmdb.Entry) []tgpool.InlineResult {
	limit := min(len(entries), inlineMaxResults)
	out := make([]tgpool.InlineResult, 0, limit)
	for _, e := range entries[:limit] {
		name := strings.TrimSpace(e.Label())
		if name == "" || e.ID <= 0 {
			continue
		}
		icon, kindLabel, urlKind := "🎬", "Movie", "movie"
		if e.Series() {
			icon, kindLabel, urlKind = "📺", "Series", "tv"
		}
		fullTitle := name
		if y := e.Year(); y > 0 {
			fullTitle = fmt.Sprintf("%s (%d)", name, y)
		}
		thumb := ""
		if p := strings.TrimSpace(e.Poster); p != "" {
			thumb = tmdbPosterBase + p
		}
		out = append(out, tgpool.InlineResult{
			ID:          fmt.Sprintf("%s:%d", urlKind, e.ID),
			Title:       fmt.Sprintf("%s · %s", fullTitle, kindLabel),
			Description: truncateRunes(strings.TrimSpace(e.Overview), 140),
			ThumbURL:    thumb,
			MessageText: fmt.Sprintf("%s %s\nhttps://www.themoviedb.org/%s/%d", icon, fullTitle, urlKind, e.ID),
		})
	}
	return out
}

func truncateRunes(s string, maxLen int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= maxLen {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:maxLen-1])) + "…"
}

// guessQuery extracts a clean search query from a video's filename/caption for prefilling inline
// search, or "" if the filename looks generic or unparseable.
func guessQuery(video media.File) string {
	p := naming.Parse(video.FileName, video.Caption)
	q := strings.TrimSpace(p.Title)
	if utf8.RuneCountInString(q) < 2 || reGenericTitle.MatchString(q) {
		return ""
	}
	return q
}

// isInlineSelection reports whether an incoming message came from selecting one of our inline
// search results.
func isInlineSelection(m tgpool.Private) bool {
	if m.ViaBot {
		return true
	}
	t := strings.TrimSpace(m.Text)
	return (strings.HasPrefix(t, "🎬 ") || strings.HasPrefix(t, "📺 ")) && strings.Contains(t, "themoviedb.org/")
}

// parseInlineHeader reads the title and year from the first line of an inline selection message
// such as "🎬 Inception (2010)\nhttps://www.themoviedb.org/movie/27205".
func parseInlineHeader(text string) (name string, year int) {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	line = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(line, "🎬"), "📺"))
	if idx := strings.LastIndex(line, "("); idx > 0 && strings.HasSuffix(line, ")") {
		if y, err := strconv.Atoi(line[idx+1 : len(line)-1]); err == nil && y >= 1880 && y <= 2100 {
			return strings.TrimSpace(line[:idx]), y
		}
	}
	return line, 0
}

func (s *Service) askConfirm(ctx context.Context, c chat, d *draft) {
	buttons := []tgpool.Button{
		{Text: confirmIndexText, Data: writeConfirmButton(d.messageID)},
	}
	if d.ref.Series {
		buttons = append(buttons, tgpool.Button{Text: changeSEText, Data: writeChangeSEButton(d.messageID)})
	}
	buttons = append(buttons, tgpool.SwitchInlineButton(searchAgainText, ""))
	text := confirmText(d.title, d.year, d.ref, d.video.FileName)
	sent, err := s.Bot.SendPrivate(ctx, c.bot, c.user, d.messageID, text, buttons)
	if err != nil {
		s.Log.Warn("cannot send confirmation", "bot", c.bot, "err", err)
	}
	d.searchMessage = sent
}

func writeConfirmButton(messageID int) string {
	return "cf:" + strconv.Itoa(messageID)
}

func readConfirmButton(data string) (int, bool) {
	id, ok := strings.CutPrefix(data, "cf:")
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(id)
	return n, err == nil && n > 0
}

func writeChangeSEButton(messageID int) string {
	return "se:" + strconv.Itoa(messageID)
}

func readChangeSEButton(data string) (int, bool) {
	id, ok := strings.CutPrefix(data, "se:")
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(id)
	return n, err == nil && n > 0
}
