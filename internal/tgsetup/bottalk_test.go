package tgsetup

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/tg"
)

const (
	pickBot  = "Choose a bot to change Bot to Bot settings."
	modeHelp = "'Enable' - your bot can talk to other bots.\n'Disable' - your bot cannot be enabled for that.\nCurrent status is: "
)

func keys(labels ...string) []Button {
	var out []Button
	for _, l := range labels {
		out = append(out, Button{Text: l, Key: true})
	}
	return out
}

// father answers by what it is sent, the way @BotFather does.
type father struct {
	replies map[string]answer
	sent    []string
	pressed []string
}

func (f *father) Send(_ context.Context, text string) (int, error) {
	f.sent = append(f.sent, text)
	return len(f.sent), nil
}

func (f *father) Reply(ctx context.Context, after int) (string, error) {
	text, _, _, err := f.Marked(ctx, after)
	return text, err
}

func (f *father) Marked(_ context.Context, after int) (string, int, []Button, error) {
	a := f.replies[f.sent[after-1]]
	return a.text, a.id, a.buttons, nil
}

func (f *father) Press(_ context.Context, _ int, data []byte) (string, int, []Button, error) {
	f.pressed = append(f.pressed, string(data))
	a := f.replies["press "+string(data)]
	return a.text, a.id, a.buttons, nil
}

func TestEnableBotToBot(t *testing.T) {
	inline := []Button{{Text: "Turn on", Data: []byte("on")}, {Text: "Open the app"}}
	for name, tc := range map[string]struct {
		settings, enabled answer
		sent              []string
		pressed           []string
		err               string
	}{
		"off, with keyboard keys": {
			settings: answer{text: modeHelp + "DISABLED", buttons: keys("Enable", "Disable")},
			enabled:  answer{text: "Success! The new status is: ENABLED. /help"},
			sent:     []string{"Enable"},
		},
		"already on": {
			settings: answer{text: modeHelp + "ENABLED", buttons: keys("Enable", "Disable")},
		},
		"no status, both keys": {
			settings: answer{text: "This lets your bot talk to bots once it is enabled.", buttons: keys("Disable", "Enable")},
			enabled:  answer{text: "Bot to Bot communication enabled."},
			sent:     []string{"Enable"},
		},
		"only a way to turn it off": {
			settings: answer{text: "Bot to Bot settings", buttons: keys("Disable")},
		},
		"inline button": {
			settings: answer{text: "This mode is off.", buttons: inline},
			enabled:  answer{text: "This mode is on.", buttons: []Button{{Text: "Turn off", Data: []byte("off")}}},
			pressed:  []string{"on"},
		},
		"persian keys": {
			settings: answer{text: "این حالت غیرفعال است", buttons: keys("غیرفعال کردن", "فعال کردن")},
			enabled:  answer{text: "این حالت فعال است"},
			sent:     []string{"فعال کردن"},
		},
		"not confirmed": {
			settings: answer{text: modeHelp + "DISABLED", buttons: keys("Enable", "Disable")},
			enabled:  answer{text: "Something went wrong."},
			sent:     []string{"Enable"},
			err:      "did not confirm bot-to-bot mode: Something went wrong.",
		},
		"nothing to choose": {
			settings: answer{text: "Use the Mini App.", buttons: []Button{{Text: "Enable in the app"}}},
			err:      "did not offer to turn bot-to-bot on: Use the Mini App. [Enable in the app]",
		},
		"someone else's bot": {
			settings: answer{text: "Invalid bot selected."},
			err:      ErrNotOwner.Error(),
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := &father{replies: map[string]answer{
				"/setbot2bot": {text: pickBot, buttons: keys("@my_lib_bot", "@lib_bot")},
				"@lib_bot":    tc.settings,
				"Enable":      tc.enabled, "فعال کردن": tc.enabled, "press on": tc.enabled,
			}}
			err := EnableBotToBot(t.Context(), f, "lib_bot")
			if tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
				t.Fatalf("err = %v, want %q", err, tc.err)
			}
			if want := append([]string{"/cancel", "/setbot2bot", "@lib_bot"}, tc.sent...); !slices.Equal(f.sent, want) {
				t.Errorf("sent %q, want %q", f.sent, want)
			}
			if !slices.Equal(f.pressed, tc.pressed) {
				t.Errorf("pressed %q, want %q", f.pressed, tc.pressed)
			}
		})
	}
}

// telegramFather is an account whose @BotFather answers over the Telegram API with keyboard keys.
type telegramFather struct {
	owned bool
	limit bool
	sent  []string
	at    []time.Time
}

func (f *telegramFather) Run(ctx context.Context, fn func(context.Context, *tg.Client) (any, error)) (any, error) {
	return fn(ctx, tg.NewClient(f))
}

func (f *telegramFather) Invoke(_ context.Context, in bin.Encoder, out bin.Decoder) error {
	var reply bin.Encoder
	switch req := in.(type) {
	case *tg.ContactsResolveUsernameRequest:
		u := &tg.User{ID: 5, Bot: true}
		u.SetAccessHash(77)
		u.SetBotCanEdit(f.owned && req.Username != "BotFather")
		reply = &tg.ContactsResolvedPeer{Peer: &tg.PeerUser{UserID: 5}, Users: []tg.UserClass{u}}
	case *tg.MessagesSendMessageRequest:
		f.sent, f.at = append(f.sent, req.Message), append(f.at, time.Now())
		reply = &tg.UpdateShortSentMessage{ID: 2 * len(f.sent)}
	case *tg.MessagesGetHistoryRequest:
		text, labels := f.answer()
		m := &tg.Message{ID: 2*len(f.sent) + 1, PeerID: &tg.PeerUser{UserID: 5}, Message: text}
		if len(labels) > 0 {
			var row tg.KeyboardButtonRow
			for _, l := range labels {
				row.Buttons = append(row.Buttons, tg.KeyboardButton{Text: l, Type: &tg.ButtonTypeDefault{}})
			}
			m.SetReplyMarkup(&tg.ReplyKeyboardMarkup{Rows: []tg.KeyboardButtonRow{row}})
		}
		reply = &tg.MessagesMessages{Messages: []tg.MessageClass{m}}
	default:
		return errors.New("unexpected request")
	}
	var b bin.Buffer
	if err := reply.Encode(&b); err != nil {
		return err
	}
	return out.Decode(&b)
}

func (f *telegramFather) answer() (string, []string) {
	switch f.sent[len(f.sent)-1] {
	case "/setbot2bot":
		if f.limit {
			f.limit = false
			return "Sorry, too many attempts. Please try again in 30 seconds.", nil
		}
		return pickBot, []string{"@lib_bot"}
	case "@lib_bot":
		return modeHelp + "DISABLED", []string{"Enable", "Disable"}
	case "Enable":
		return "Success! The new status is: ENABLED.", nil
	}
	return "OK", nil
}

func TestBotFatherIsNeverHurried(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &telegramFather{owned: true}
		r := &Runner{S: f}
		// Each call opens a chat of its own, and the gap has to hold between them too.
		if err := errors.Join(r.AllowBotTalk(t.Context(), "lib_bot"), r.EnableInline(t.Context(), "lib_bot")); err != nil {
			t.Fatal(err)
		}
		want := []string{"/cancel", "/setbot2bot", "@lib_bot", "Enable", "/cancel", "/setinline", "@lib_bot", DefaultInlinePlaceholder}
		if !slices.Equal(f.sent, want) {
			t.Fatalf("sent %q", f.sent)
		}
		for i := 1; i < len(f.at); i++ {
			if gap := f.at[i].Sub(f.at[i-1]); gap < MessageGap {
				t.Errorf("%q came %v after %q", f.sent[i], gap, f.sent[i-1])
			}
		}
	})
}

func TestARateLimitIsWaitedOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &telegramFather{owned: true, limit: true}
		if err := (&Runner{S: f}).AllowBotTalk(t.Context(), "lib_bot"); err != nil {
			t.Fatal(err)
		}
		if gap := f.at[2].Sub(f.at[1]); gap < 30*time.Second {
			t.Fatalf("tried again after %v", gap)
		}
	})
}

func TestBotFatherIsNotAskedAboutAForeignBot(t *testing.T) {
	f := &telegramFather{}
	r := &Runner{S: f}
	for _, turnOn := range []func(context.Context, string) error{r.AllowBotTalk, r.EnableInline} {
		if err := turnOn(t.Context(), "lib_bot"); !errors.Is(err, ErrNotOwner) {
			t.Fatalf("err = %v", err)
		}
	}
	if len(f.sent) != 0 {
		t.Fatalf("sent %q", f.sent)
	}
}
