package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/tg"

	"github.com/Aryan-mor/kino/internal/catalog"
	"github.com/Aryan-mor/kino/internal/tgpool"
	"github.com/Aryan-mor/kino/internal/tguser"
)

const (
	testLibrary = int64(1234567)
	testMirror  = int64(2345678)
	plainAdmin  = int64(10)
	libOwner    = int64(20)
)

// twoAccounts is a Telegram with two signed-in accounts. A call that names no account goes to the
// other one each time, which is the worst order the map in tguser.Manager can give.
type twoAccounts struct {
	turn int
	// used is the account behind every request that changes something.
	used []int64
	// father is what @BotFather said last to an account, and bots who owns which bot.
	father map[int64]string
	bots   map[string]int64
	// room is how many bots fit in an account.
	room int
}

func newTwoAccounts() *twoAccounts {
	return &twoAccounts{father: map[int64]string{}, bots: map[string]int64{"spare_bot": libOwner, "other_bot": plainAdmin}}
}

func (a *twoAccounts) Views() []tguser.View {
	return []tguser.View{{UserID: plainAdmin, Connected: true, Admin: true}, {UserID: libOwner, Connected: true, Admin: true}}
}

func (a *twoAccounts) Run(ctx context.Context, fn func(context.Context, *tg.Client) (any, error)) (any, error) {
	id := tguser.UserOf(ctx)
	if id == 0 {
		id = []int64{plainAdmin, libOwner}[a.turn%2]
		a.turn++
	}
	return fn(ctx, tg.NewClient(oneOfTwo{a, id}))
}

// stayedOn fails unless every step named its account and every change came from the wanted one.
func (a *twoAccounts) stayedOn(t *testing.T, want int64) {
	t.Helper()
	if a.turn != 0 {
		t.Errorf("%d steps named no account", a.turn)
	}
	if len(a.used) == 0 || slices.ContainsFunc(a.used, func(id int64) bool { return id != want }) {
		t.Errorf("the job ran on the accounts %v, want only %d", a.used, want)
	}
}

type oneOfTwo struct {
	*twoAccounts
	self int64
}

// hash is the access hash this account has for something. Telegram refuses the hash of another.
func (c oneOfTwo) hash(id int64) int64 { return c.self*1_000_000_000 + id }

func (c oneOfTwo) channel(id int64) *tg.Channel {
	ch := &tg.Channel{ID: id, Title: "Channel", Photo: &tg.ChatPhotoEmpty{}}
	ch.SetAccessHash(c.hash(id))
	return ch
}

func (c oneOfTwo) Invoke(_ context.Context, in bin.Encoder, out bin.Decoder) error {
	reply, err := c.answer(in)
	if err != nil {
		return err
	}
	var b bin.Buffer
	if err := reply.Encode(&b); err != nil {
		return err
	}
	return out.Decode(&b)
}

func (c oneOfTwo) answer(in bin.Encoder) (bin.Encoder, error) {
	switch req := in.(type) {
	case *tg.MessagesGetDialogsRequest:
		return &tg.MessagesDialogs{Chats: []tg.ChatClass{c.channel(testLibrary), c.channel(testMirror)}}, nil
	case *tg.ChannelsGetParticipantRequest:
		var who tg.ChannelParticipantClass = &tg.ChannelParticipantCreator{UserID: c.self}
		if c.self != libOwner {
			who = &tg.ChannelParticipantAdmin{UserID: c.self, AdminRights: tg.ChatAdminRights{PostMessages: true}}
		}
		return &tg.ChannelsChannelParticipant{Participant: who}, nil
	case *tg.MessagesGetHistoryRequest:
		return &tg.MessagesMessages{Messages: []tg.MessageClass{
			&tg.Message{ID: 2, PeerID: &tg.PeerUser{UserID: 1}, Message: c.father[c.self]},
		}}, nil
	case *tg.ContactsResolveUsernameRequest:
		u := &tg.User{ID: 5, Bot: true}
		u.SetAccessHash(c.hash(5))
		u.SetUsername(req.Username)
		return &tg.ContactsResolvedPeer{Peer: &tg.PeerUser{UserID: 5}, Users: []tg.UserClass{u}}, nil
	}

	c.used = append(c.used, c.self)
	switch req := in.(type) {
	case *tg.ChannelsCreateChannelRequest:
		return &tg.Updates{Chats: []tg.ChatClass{c.channel(testMirror)}}, nil
	case *tg.ChannelsCheckUsernameRequest:
		return &tg.BoolTrue{}, c.owns(req.Channel)
	case *tg.ChannelsUpdateUsernameRequest:
		return &tg.BoolTrue{}, c.owns(req.Channel)
	case *tg.ChannelsEditAdminRequest:
		return &tg.Updates{}, c.owns(req.Channel)
	case *tg.ChannelsDeleteChannelRequest:
		return &tg.Updates{}, c.owns(req.Channel)
	case *tg.AccountUpdateNotifySettingsRequest:
		return &tg.BoolTrue{}, nil
	case *tg.FoldersEditPeerFoldersRequest:
		return &tg.Updates{}, nil
	case *tg.MessagesSendMessageRequest:
		c.father[c.self] = c.botFather(req.Message)
		return &tg.UpdateShortSentMessage{ID: 1}, nil
	}
	return nil, fmt.Errorf("unexpected request %T", in)
}

func (c oneOfTwo) owns(in tg.InputChannelClass) error {
	if ch, ok := in.(*tg.InputChannel); !ok || ch.AccessHash != c.hash(ch.ChannelID) {
		return fmt.Errorf("account %d used a foreign channel hash", c.self)
	}
	return nil
}

func (c oneOfTwo) botFather(text string) string {
	name := strings.TrimPrefix(text, "@")
	owner, known := c.bots[name]
	switch {
	case text == "/newbot" && c.room == 0:
		return "That I cannot do. You come to me with more than 20 bots."
	case text == "/mybots":
		var mine []string
		for bot, owner := range c.bots {
			if owner == c.self {
				mine = append(mine, "@"+bot)
			}
		}
		return "Choose a bot: " + strings.Join(mine, " ")
	case known && owner == c.self:
		return testToken(5)
	case known:
		return "Invalid bot selected."
	case strings.HasSuffix(name, "bot") && !strings.HasPrefix(name, "/"):
		c.room--
		c.bots[name] = c.self
		return "Done! Use this token: " + testToken(5)
	}
	return "OK"
}

func testToken(bot int64) string { return fmt.Sprintf("%09d:%s", bot, strings.Repeat("a", 35)) }

func TestAMirrorIsMadeByOneAccount(t *testing.T) {
	for name, fresh := range map[string]bool{"with the bots there are": false, "with a new bot": true} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				users := newTwoAccounts()
				users.room = 1
				// The pool is empty, so the job stops after the promotions and removes the channel again.
				var removed bool
				_, err := createMirror(t.Context(), nil, &tgpool.Pool{}, users, testEnv(t), testLibrary, "Films", true, "", nil, fresh,
					func(text, _ string) { removed = removed || text == "Unfinished channel removed" })
				if err == nil || err.Error() != "no bot is connected" {
					t.Errorf("err = %v", err)
				}
				if !removed {
					t.Error("the unfinished channel is still there")
				}
				users.stayedOn(t, libOwner)
			})
		})
	}
}

func TestBotsAreMadeAndReusedByOneAccount(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		users, jobs := newTwoAccounts(), &panelJobs{}
		do := jobs.botActions(users, testEnv(t), testLibrary)
		run := func(action string, body map[string]any) error {
			if _, err := do(nil, action, body); err != nil {
				t.Fatal(err)
			}
			for jobs.view().Running {
				time.Sleep(time.Second)
			}
			if text := jobs.view().Error; text != "" {
				return errors.New(text)
			}
			return nil
		}

		users.room = 2
		if err := run("create", map[string]any{"count": 2.0}); err != nil {
			t.Error(err)
		}
		users.stayedOn(t, libOwner)

		if err := run("create", map[string]any{"count": 1.0}); err == nil || jobs.draft == nil {
			t.Fatalf("a full account made a bot, err = %v", err)
		}
		if err := run("reuse", map[string]any{"usernames": []any{"spare_bot"}}); err != nil {
			t.Error(err)
		}
		users.stayedOn(t, libOwner)
	})
}

func TestAMirrorIsChangedByTheAccountThatOwnsIt(t *testing.T) {
	mirror := catalog.Mirror{ChannelID: testMirror, Title: "Films"}
	for name, change := range map[string]func(context.Context, botAccounts) error{
		"made public": func(ctx context.Context, users botAccounts) error {
			name, err := setMirrorPublic(ctx, users, mirror, true)
			if err == nil && !strings.HasPrefix(name, "films_") {
				return fmt.Errorf("the public name is %q", name)
			}
			return err
		},
		"made private": func(ctx context.Context, users botAccounts) error {
			_, err := setMirrorPublic(ctx, users, mirror, false)
			return err
		},
		"muted": func(ctx context.Context, users botAccounts) error {
			return muteChannel(ctx, users, fmt.Sprintf("-100%d", testMirror))
		},
	} {
		t.Run(name, func(t *testing.T) {
			users := newTwoAccounts()
			if err := change(t.Context(), users); err != nil {
				t.Fatal(err)
			}
			users.stayedOn(t, libOwner)
		})
	}
}

func testEnv(t *testing.T) string {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("TELEGRAM_BOT_TOKENS="+testToken(9)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
