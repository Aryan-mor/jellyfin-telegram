package version

import (
	"context"
	"errors"
	"testing"
)

func TestTryAutoDisabledByDefault(t *testing.T) {
	oldVersion, oldFetch := Version, Fetch
	t.Cleanup(func() {
		Version = oldVersion
		Fetch = oldFetch
	})
	Version = "1.0.0"
	Fetch = func(context.Context) (Release, error) {
		return Release{Tag: "v1.0.1", URL: "https://example.test"}, nil
	}
	called := 0
	applied, err := TryAuto(context.Background(), Auto{
		Enabled: func() bool { return false },
		Apply: func(context.Context) error {
			called++
			return nil
		},
	})
	if err != nil || applied || called != 0 {
		t.Fatalf("disabled: applied=%v called=%d err=%v", applied, called, err)
	}
}

func TestTryAutoSkipsWhenPlaying(t *testing.T) {
	oldVersion, oldFetch := Version, Fetch
	t.Cleanup(func() {
		Version = oldVersion
		Fetch = oldFetch
	})
	Version = "1.0.0"
	Fetch = func(context.Context) (Release, error) {
		return Release{Tag: "v1.0.1", URL: "https://example.test"}, nil
	}
	called := 0
	applied, err := TryAuto(context.Background(), Auto{
		Enabled: func() bool { return true },
		Playing: func() bool { return true },
		Apply: func(context.Context) error {
			called++
			return nil
		},
	})
	if err != nil || applied || called != 0 {
		t.Fatalf("playing: applied=%v called=%d err=%v", applied, called, err)
	}
}

func TestTryAutoAppliesWhenIdle(t *testing.T) {
	oldVersion, oldFetch := Version, Fetch
	t.Cleanup(func() {
		Version = oldVersion
		Fetch = oldFetch
	})
	Version = "1.0.0"
	Fetch = func(context.Context) (Release, error) {
		return Release{Tag: "v1.0.1", URL: "https://example.test"}, nil
	}
	called := 0
	applied, err := TryAuto(context.Background(), Auto{
		Enabled: func() bool { return true },
		Playing: func() bool { return false },
		Apply: func(context.Context) error {
			called++
			return nil
		},
	})
	if err != nil || !applied || called != 1 {
		t.Fatalf("idle: applied=%v called=%d err=%v", applied, called, err)
	}
}

func TestTryAutoReportsApplyError(t *testing.T) {
	oldVersion, oldFetch := Version, Fetch
	t.Cleanup(func() {
		Version = oldVersion
		Fetch = oldFetch
	})
	Version = "1.0.0"
	Fetch = func(context.Context) (Release, error) {
		return Release{Tag: "v1.0.1", URL: "https://example.test"}, nil
	}
	want := errors.New("disk full")
	applied, err := TryAuto(context.Background(), Auto{
		Enabled: func() bool { return true },
		Playing: func() bool { return false },
		Apply:   func(context.Context) error { return want },
	})
	if applied || !errors.Is(err, want) {
		t.Fatalf("error: applied=%v err=%v", applied, err)
	}
}
