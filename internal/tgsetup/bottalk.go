package tgsetup

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// screen is one BotFather message with the buttons under it.
type screen struct {
	text    string
	msgID   int
	buttons []Button
}

// String is the whole message on one line with its buttons, for an error someone has to act on.
func (s screen) String() string {
	line := strings.Join(strings.Fields(s.text), " ")
	for _, b := range s.buttons {
		line += " [" + b.Text + "]"
	}
	return line
}

// EnableBotToBot turns on Bot-to-Bot Communication Mode for a bot this account owns, with the
// BotFather command /setbot2bot. ErrNotOwner is returned only when BotFather refuses the bot.
func EnableBotToBot(ctx context.Context, m Menu, username string) error {
	name := strings.TrimPrefix(strings.TrimSpace(username), "@")
	if name == "" {
		return errors.New("a bot username is required")
	}
	_, _ = say(ctx, m, "/cancel")
	if _, err := ask(ctx, m, "/setbot2bot"); err != nil {
		return err
	}
	// The bots are offered as keyboard keys, and a key only sends its text. Writing the name does the same.
	settings, err := ask(ctx, m, "@"+name)
	if err != nil {
		return err
	}
	if on, known := statedMode(settings.text); known && on {
		return nil
	}
	enable := findButton(settings.buttons, isEnable)
	if enable == nil {
		if settings.modeOn() {
			return nil
		}
		return fmt.Errorf("@BotFather did not offer to turn bot-to-bot on: %s", settings)
	}
	done, err := choose(ctx, m, settings.msgID, *enable)
	if err != nil {
		return err
	}
	if !done.modeOn() {
		return fmt.Errorf("@BotFather did not confirm bot-to-bot mode: %s", done)
	}
	return nil
}

// ask sends one message and returns BotFather's answer. A refusal comes back as the error.
func ask(ctx context.Context, m Menu, text string) (screen, error) {
	after, err := m.Send(ctx, text)
	if err != nil {
		return screen{}, err
	}
	reply, msgID, buttons, err := m.Marked(ctx, after)
	if err != nil {
		return screen{}, err
	}
	return screen{reply, msgID, buttons}, classify(reply)
}

// choose uses a button: a keyboard key is sent as a message, an inline button is pressed.
func choose(ctx context.Context, m Menu, msgID int, b Button) (screen, error) {
	if b.Key {
		return ask(ctx, m, b.Text)
	}
	text, id, buttons, err := m.Press(ctx, msgID, b.Data)
	if err != nil {
		return screen{}, err
	}
	return screen{text, id, buttons}, classify(text)
}

var (
	// reStated is the line BotFather ends its settings with, such as "Current status is: DISABLED".
	reStated = regexp.MustCompile(`(?i)\bstatus is:?\s*(enabled|disabled|on|off)\b`)
	// reMode is a looser sentence. An explanation can hold one too, so it is only read when there is
	// nothing left to choose.
	reMode = regexp.MustCompile(`(?i)\b(?:is|now|already|communication|mode)\s+(enabled|disabled|on|off)\b`)
)

func statedMode(text string) (on, known bool) {
	return lastMode(reStated, text)
}

func lastMode(re *regexp.Regexp, text string) (on, known bool) {
	all := re.FindAllStringSubmatch(text, -1)
	if len(all) == 0 {
		return false, false
	}
	word := strings.ToLower(all[len(all)-1][1])
	return word == "enabled" || word == "on", true
}

// modeOn reports that the message says the mode is on. Anything unclear is not on.
func (s screen) modeOn() bool {
	if on, known := statedMode(s.text); known {
		return on
	}
	if findButton(s.buttons, isEnable) != nil {
		return false
	}
	if on, known := lastMode(reMode, s.text); known {
		return on
	}
	if strings.Contains(s.text, "غیرفعال") || strings.Contains(s.text, "غیر فعال") || strings.Contains(s.text, "خاموش است") {
		return false
	}
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(s.text)), "success") ||
		strings.Contains(s.text, "فعال است") || strings.Contains(s.text, "فعال شد") || strings.Contains(s.text, "روشن است") ||
		findButton(s.buttons, isDisable) != nil
}

// findButton returns the first button that can be used and has the wanted label. A link or a
// Mini App button cannot be used from here.
func findButton(buttons []Button, wanted func(string) bool) *Button {
	for i := range buttons {
		if b := &buttons[i]; (b.Key || len(b.Data) > 0) && wanted(strings.ToLower(b.Text)) {
			return b
		}
	}
	return nil
}

func isDisable(label string) bool {
	return strings.Contains(label, "disable") || strings.Contains(label, "turn off") ||
		strings.Contains(label, "خاموش") || strings.Contains(label, "غیرفعال") || strings.Contains(label, "غیر فعال")
}

func isEnable(label string) bool {
	return !isDisable(label) && (strings.Contains(label, "enable") || strings.Contains(label, "turn on") ||
		strings.Contains(label, "روشن") || strings.Contains(label, "فعال"))
}
