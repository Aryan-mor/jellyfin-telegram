package main

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Aryan-mor/kino/internal/catalog"
	"github.com/Aryan-mor/kino/internal/newsfeed"
	"github.com/Aryan-mor/kino/internal/setup"
	"github.com/Aryan-mor/kino/internal/tgsource"
)

type fakeDirect struct {
	set   tgsource.Settings
	added []string
}

func (f *fakeDirect) Settings(context.Context) (tgsource.Settings, error) { return f.set, nil }
func (f *fakeDirect) Save(_ context.Context, next tgsource.Settings) error {
	f.set = next
	return nil
}
func (f *fakeDirect) Add(_ context.Context, input string) (catalog.Source, error) {
	f.added = append(f.added, input)
	return catalog.Source{Username: input}, nil
}

type fakeNews struct {
	set   newsfeed.Settings
	added []string
}

func (f *fakeNews) Settings(context.Context) (newsfeed.Settings, error) { return f.set, nil }
func (f *fakeNews) Save(_ context.Context, next newsfeed.Settings) error {
	f.set = next
	return nil
}
func (f *fakeNews) Add(_ context.Context, input string) (catalog.Source, error) {
	f.added = append(f.added, input)
	return catalog.Source{Username: input}, nil
}

func TestApplyOnboardingSourcesAddsChannelsOnce(t *testing.T) {
	dir := t.TempDir()
	if err := setup.WriteOnboarding(dir, setup.OnboardingSources{
		Direct: setup.ChannelPick{Enabled: true, AutoAdd: true, Channels: []string{"@films"}},
		News:   setup.ChannelPick{Enabled: true, AutoAdd: false, Channels: []string{"@news"}},
	}); err != nil {
		t.Fatal(err)
	}
	direct, news := &fakeDirect{set: tgsource.Defaults()}, &fakeNews{set: newsfeed.Defaults()}
	applyOnboardingSources(context.Background(), dir, direct, news, nil, nil)
	if !direct.set.Enabled || !direct.set.AutoAdd || len(direct.added) != 1 || direct.added[0] != "@films" {
		t.Fatalf("direct %+v %v", direct.set, direct.added)
	}
	if !news.set.Enabled || news.set.AutoAdd || len(news.added) != 1 || news.added[0] != "@news" {
		t.Fatalf("news %+v %v", news.set, news.added)
	}
	if _, ok, err := setup.ReadOnboarding(dir); err != nil || ok {
		t.Fatalf("file left behind %v %v", ok, err)
	}
	applyOnboardingSources(context.Background(), dir, direct, news, nil, nil)
	if len(direct.added) != 1 || len(news.added) != 1 {
		t.Fatalf("applied twice %v %v", direct.added, news.added)
	}
}

func TestApplyOnboardingMissingFileDoesNothing(t *testing.T) {
	direct := &fakeDirect{set: tgsource.Defaults()}
	applyOnboardingSources(context.Background(), filepath.Join(t.TempDir(), "missing"), direct, nil, nil, nil)
	if direct.set.Enabled || len(direct.added) != 0 {
		t.Fatalf("%+v %v", direct.set, direct.added)
	}
}
