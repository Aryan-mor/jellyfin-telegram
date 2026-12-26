package tgsearch

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/gotd/td/tgerr"

	"github.com/Aryan-mor/kino/internal/catalog"
	"github.com/Aryan-mor/kino/internal/tguser"
)

type seriesTG struct {
	chainTG
	copyErr, readyErr error
}

// SearchChannel honours limit, like Telegram.
func (f *seriesTG) SearchChannel(_ context.Context, _ tguser.SourceRef, _ string, limit int) ([]tguser.SearchHit, error) {
	return f.channel[:min(limit, len(f.channel))], nil
}

func (f *seriesTG) InReady(ctx context.Context, tag string) (bool, error) {
	if f.readyErr != nil {
		return false, f.readyErr
	}
	return f.chainTG.InReady(ctx, tag)
}

func (f *seriesTG) Copy(ctx context.Context, ref tguser.SourceRef, ids []int) error {
	if f.copyErr != nil {
		return f.copyErr
	}
	return f.chainTG.Copy(ctx, ref, ids)
}

func show() Query {
	return Query{TMDB: 1396, Year: 2008, Title: "Breaking Bad", Request: true}
}

func episodes(n int) []tguser.SearchHit {
	var out []tguser.SearchHit
	for i := 1; i <= n; i++ {
		out = append(out, tguser.SearchHit{
			ChannelID: 42, MessageID: i, Name: fmt.Sprintf("Breaking.Bad.2008.S01E%02d.mkv", i), Video: true, Size: 30,
		})
	}
	return out
}

func seriesService(tg *seriesTG, now *time.Time) *Service {
	return &Service{
		TG: tg, Want: listWant{show()},
		Lists: memLists{sources: []catalog.Source{{ID: 1, ChannelID: 42, Enabled: true}}},
		Now:   func() time.Time { return *now },
		Sleep: func(context.Context, time.Duration) error { return nil },
	}
}

func TestPassesFillALongSeriesFromADirectChannel(t *testing.T) {
	tg := &seriesTG{chainTG: chainTG{channel: episodes(50)}}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := seriesService(tg, &now)
	for range 20 {
		s.pass(context.Background())
		now = now.Add(15 * time.Minute)
	}
	got := map[int]bool{}
	for _, id := range tg.got {
		got[id] = true
	}
	if len(tg.got) != 50 || len(got) != 50 {
		t.Fatalf("copied %d files, %d episodes", len(tg.got), len(got))
	}
	// The pass that found nothing new put the series back on the slow schedule.
	if !s.coolingDown(context.Background(), show()) {
		t.Fatal("a series with nothing new is still due")
	}
}

func TestHeldEpisodesLeaveTheHashtagStepItsTurn(t *testing.T) {
	tg := &seriesTG{chainTG: chainTG{
		fakeTG: fakeTG{hits: []tguser.SearchHit{
			{ChannelID: 4, MessageID: 91, Caption: "#tm_tv_1396_1_1_en", Video: true, Size: 30},
			{ChannelID: 4, MessageID: 92, Caption: "#tm_tv_1396_1_2", Video: true, Size: 30},
		}},
		channel: episodes(1),
	}}
	now := time.Now()
	s := seriesService(tg, &now)
	var last Outcome
	s.Report = func(_ context.Context, _ Query, o Outcome) { last = o }
	s.pass(context.Background())
	now = now.Add(15 * time.Minute)
	s.pass(context.Background())
	if fmt.Sprint(tg.got) != "[1 92]" {
		t.Fatalf("copied %v", tg.got)
	}
	// Everything found is held, so the request is not reported as missing.
	now = now.Add(7 * time.Hour)
	s.pass(context.Background())
	if last != Have || len(tg.got) != 2 {
		t.Fatalf("outcome %v, copied %v", last, tg.got)
	}
}

func TestAFloodWaitBacksOffWithoutUsingATry(t *testing.T) {
	flood := tgerr.New(420, "FLOOD_WAIT_120")
	for name, tg := range map[string]*seriesTG{
		"copy":  {chainTG: chainTG{channel: episodes(1)}, copyErr: flood},
		"ready": {chainTG: chainTG{channel: episodes(1)}, readyErr: flood},
	} {
		now := time.Now()
		s := seriesService(tg, &now)
		s.pass(context.Background())
		if _, tries := s.seenState(context.Background(), "#tm_tv_1396_1_1"); tries != 0 || !s.backoffTil.After(now) {
			t.Fatalf("%s: tries %d, backoff until %v", name, tries, s.backoffTil)
		}
	}
}

func TestAFillingSeriesGoesBehindOtherRequests(t *testing.T) {
	ctx := context.Background()
	s := &Service{}
	s.noteSearched(ctx, show(), Copied)
	queries := []Query{show(), {TMDB: 603, Movie: true, Request: true}, {TMDB: 604, Movie: true}}
	s.order(ctx, queries)
	if queries[0].TMDB != 603 || queries[1].TMDB != 1396 || queries[2].TMDB != 604 {
		t.Fatal(queries)
	}
}
