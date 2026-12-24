package mirrorindex

import (
	"errors"
	"slices"
	"testing"

	"github.com/Aryan-mor/kino/internal/sign"
)

func TestAnIndexOpensOnlyAsItWasSealed(t *testing.T) {
	key, err := sign.LoadOrCreate(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	index := New(20, []Entry{{Message: 9, Doc: 2, Size: 5}, {Message: 3, Doc: 1, Size: 4}})
	data, caption, err := Seal(key, 77, index)
	if err != nil {
		t.Fatal(err)
	}

	got, err := Open(data, caption, 77, 21)
	if err != nil || got.Top != 20 || !slices.Equal(got.Entries, index.Entries) || got.Entries[0].Message != 3 {
		t.Fatalf("got %+v, %v", got, err)
	}

	changed := slices.Clone(data)
	changed[len(changed)-1]++
	for name, open := range map[string]func() (Index, error){
		"other bytes":                 func() (Index, error) { return Open(changed, caption, 77, 21) },
		"other channel":               func() (Index, error) { return Open(data, caption, 78, 21) },
		"unsigned":                    func() (Index, error) { return Open(data, Tag, 77, 21) },
		"posted before what it lists": func() (Index, error) { return Open(data, caption, 77, 20) },
	} {
		if _, err := open(); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
