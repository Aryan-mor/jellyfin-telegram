package share

import (
	"os"
	"testing"

	"github.com/Aryan-mor/kino/internal/tgsetup"
)

// The fake @BotFather needs no rest between messages.
func TestMain(m *testing.M) {
	tgsetup.MessageGap = 0
	os.Exit(m.Run())
}
