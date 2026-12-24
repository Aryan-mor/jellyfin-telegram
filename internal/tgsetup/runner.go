package tgsetup

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"

	"github.com/Aryan-mor/kino/internal/tguser"
)

// Session runs a function on the signed-in account. *tguser.Manager is one.
type Session interface {
	Run(ctx context.Context, fn func(context.Context, *tg.Client) (any, error)) (any, error)
}

// Found is what setup learned or made. Tokens are secrets: they stay on the server.
type Found struct {
	ChannelID int64
	Title     string
	Tokens    []string
	// Bots are the usernames behind Tokens.
	Bots []string
	// Skipped are bot admins of the channel that this account does not own.
	Skipped []string
	// Waiting are bots in Bots that the owner of the channel must make admins. Telegram does not let
	// an account that just became an admin add others.
	Waiting []string
	// Owned is set when no new bot can be made because the account already has 20.
	// The caller shows them and asks which ones to reuse.
	Owned []OwnedBot
}

// Runner does the automatic setup steps on one account.
type Runner struct {
	S Session
	// Promoter makes the bots admins. Nil leaves that to S.
	Promoter Session
	// Pause is how long to wait between two new bots, so BotFather is not hurried.
	Pause time.Duration
}

// MaxBots is how many bots one setup makes at most.
const MaxBots = 10

// Existing reads a channel that was set up before and takes back the bots this account owns.
func (r *Runner) Existing(ctx context.Context, channel string) (Found, error) {
	val, err := r.talk(ctx, func(ctx context.Context, api *tg.Client) (any, error) {
		ch, err := tguser.ResolveChannelInput(ctx, api, channel)
		if err != nil {
			return nil, err
		}
		admins, err := BotAdmins(ctx, api, ch.ID, ch.AccessHash)
		if err != nil {
			return nil, err
		}
		found := Found{ChannelID: ch.ID, Title: ch.Title}
		if len(admins) == 0 {
			return found, nil
		}
		chat, err := newBotFatherChat(ctx, api)
		if err != nil {
			return nil, err
		}
		for _, a := range admins {
			bot, err := TokenOf(ctx, chat, a.Username)
			switch {
			case errors.Is(err, ErrNotOwner):
				found.Skipped = append(found.Skipped, a.Username)
			case err != nil:
				return nil, err
			case bot.ID != a.ID:
				// The token belongs to another bot than the one asked for. Never trust it.
				found.Skipped = append(found.Skipped, a.Username)
			default:
				found.Tokens = append(found.Tokens, bot.Token)
				found.Bots = append(found.Bots, bot.Username)
			}
		}
		return found, nil
	})
	if err != nil {
		return Found{}, err
	}
	return val.(Found), nil
}

// CreateOptions says what to make. A Channel given as text is used as it is, otherwise a new one is made.
type CreateOptions struct {
	Title   string
	Channel string
	Bots    int
}

// Step is one line of progress. state is "wait" while the work is unfinished, "ok" only after it
// has succeeded, and "bad" when it failed. A line is never "ok" on a guess.
type Step func(text, state string)

// Create makes the channel if none is given, then the bots, and makes them admins. On a failure it
// returns what was done so far together with the error.
func (r *Runner) Create(ctx context.Context, o CreateOptions, progress Step) (Found, error) {
	if progress == nil {
		progress = func(string, string) {}
	}
	if o.Bots < 1 || o.Bots > MaxBots {
		return Found{}, fmt.Errorf("choose between 1 and %d bots", MaxBots)
	}
	title := strings.TrimSpace(o.Title)
	if title == "" {
		title = "Jellyfin library"
	}
	var found Found
	var hash int64

	fresh := strings.TrimSpace(o.Channel) == ""
	opening := "Opening the channel"
	if fresh {
		opening = "Creating the channel"
	}
	progress(opening, "wait")
	val, err := r.S.Run(ctx, func(ctx context.Context, api *tg.Client) (any, error) {
		if !fresh {
			ch, err := tguser.ResolveChannelInput(ctx, api, o.Channel)
			if err != nil {
				return nil, err
			}
			return Created{ID: ch.ID, AccessHash: ch.AccessHash, Title: ch.Title}, nil
		}
		return CreateChannel(ctx, api, title, "")
	})
	if err != nil {
		progress(opening, "bad")
		return found, err
	}
	ch := val.(Created)
	found.ChannelID, found.Title, hash = ch.ID, ch.Title, ch.AccessHash
	if fresh {
		progress(fmt.Sprintf("Channel %q created", ch.Title), "ok")
		progress("Moving the channel to Archive", "wait")
		if err := r.archive(ctx, ch.ID, hash); err != nil {
			progress("Moving the channel to Archive", "bad")
			return found, err
		}
		progress("Channel moved to Archive", "ok")
		// Muting is a comfort, not a requirement: a channel that stays loud is still a working library.
		progress("Muting the channel", "wait")
		if err := r.mute(ctx, ch.ID, hash); err != nil {
			progress("Could not mute the channel: "+err.Error(), "bad")
		} else {
			progress("Channel muted", "ok")
		}
	} else {
		progress(fmt.Sprintf("Channel %q found", ch.Title), "ok")
	}

	for i := 1; i <= o.Bots; i++ {
		if i > 1 {
			if err := sleep(ctx, r.Pause); err != nil {
				return found, err
			}
		}
		making := fmt.Sprintf("Creating bot %d of %d", i, o.Bots)
		progress(making, "wait")
		bot, err := r.newBot(ctx, botName(), progress)
		if errors.Is(err, ErrTooManyBots) {
			progress(making, "bad")
			progress("Listing the bots you already have", "wait")
			owned, lerr := r.Owned(ctx)
			if lerr != nil || len(owned) == 0 {
				progress("Listing the bots you already have", "bad")
				if lerr != nil {
					return found, fmt.Errorf("%w, and the existing bots could not be listed: %v", ErrTooManyBots, lerr)
				}
				return found, ErrTooManyBots
			}
			progress("Listing the bots you already have", "ok")
			found.Owned = excludeOwned(owned, found.Bots)
			if len(found.Owned) == 0 {
				return found, ErrTooManyBots
			}
			return found, ErrTooManyBots
		}
		if err != nil {
			progress(making, "bad")
			return found, err
		}
		progress(fmt.Sprintf("Bot @%s created", bot.Username), "ok")
		admin := fmt.Sprintf("Making @%s an admin", bot.Username)
		progress(admin, "wait")
		// The token is kept before the admin step, so a failure there loses nothing.
		found.Tokens = append(found.Tokens, bot.Token)
		found.Bots = append(found.Bots, bot.Username)
		if err := r.promote(ctx, ch, bot.Username); err != nil {
			progress(admin, "bad")
			if r.Promoter == nil && IsTooNewAdmin(err) {
				found.Waiting = append(found.Waiting, bot.Username)
				continue
			}
			return found, err
		}
		progress(fmt.Sprintf("@%s is an admin", bot.Username), "ok")
	}
	return found, nil
}

// IsTooNewAdmin reports that the account became an admin too recently to add others.
func IsTooNewAdmin(err error) bool { return tgerr.Is(err, "FRESH_CHANGE_ADMINS_FORBIDDEN") }

// WaitingError names the bots that are not admins yet, or is nil when all of them are.
func (f Found) WaitingError() error {
	if len(f.Waiting) == 0 {
		return nil
	}
	return fmt.Errorf("Telegram does not let this account add admins yet. Ask the owner of the channel to add these bots: @%s", strings.Join(f.Waiting, " @"))
}

// promote makes a bot an admin of the channel. The access hash of ch belongs to S, so a Promoter
// looks the channel up itself.
func (r *Runner) promote(ctx context.Context, ch Created, username string) error {
	session := r.S
	if r.Promoter != nil {
		session = r.Promoter
	}
	_, err := session.Run(ctx, func(ctx context.Context, api *tg.Client) (any, error) {
		hash := ch.AccessHash
		if r.Promoter != nil {
			own, err := tguser.ResolveChannelInput(ctx, api, strconv.FormatInt(ch.ID, 10))
			if err != nil {
				return nil, err
			}
			hash = own.AccessHash
		}
		bot, err := ResolveBot(ctx, api, username)
		if err != nil {
			return nil, err
		}
		return nil, PromoteBot(ctx, api, ch.ID, hash, bot)
	})
	return err
}

// NewBotFor makes one bot and makes it an admin of every channel. The token is returned even when a
// later channel refuses the admin step, so the caller can still keep it.
func (r *Runner) NewBotFor(ctx context.Context, channels []Created, progress Step) (Bot, error) {
	if progress == nil {
		progress = func(string, string) {}
	}
	if len(channels) == 0 {
		return Bot{}, errors.New("no channel to add the bot to")
	}
	making := "Creating a bot"
	progress(making, "wait")
	bot, err := r.newBot(ctx, botName(), progress)
	if err != nil {
		progress(making, "bad")
		return Bot{}, err
	}
	progress(fmt.Sprintf("Bot @%s created", bot.Username), "ok")
	for _, ch := range channels {
		admin := fmt.Sprintf("Making @%s an admin of %s", bot.Username, ch.Title)
		if strings.TrimSpace(ch.Title) == "" {
			admin = fmt.Sprintf("Making @%s an admin", bot.Username)
		}
		progress(admin, "wait")
		if err := r.promote(ctx, ch, bot.Username); err != nil {
			progress(admin, "bad")
			return bot, err
		}
		progress(fmt.Sprintf("@%s is an admin", bot.Username), "ok")
	}
	return bot, nil
}

// ReuseOptions says which existing bots replace their token and join the channel. Tokens and Bots
// are ones already made in this run; they are kept and not revoked again.
type ReuseOptions struct {
	ChannelID int64
	Title     string
	Tokens    []string
	Bots      []string
	Usernames []string
}

// Reuse revokes the token of each chosen bot and makes that bot an admin of the channel.
// Revoking is what drops the old token, so only this install can use the bot afterwards.
func (r *Runner) Reuse(ctx context.Context, o ReuseOptions, progress Step) (Found, error) {
	if progress == nil {
		progress = func(string, string) {}
	}
	names := make([]string, 0, len(o.Usernames))
	seen := map[string]bool{}
	for _, raw := range o.Usernames {
		name := strings.TrimPrefix(strings.TrimSpace(raw), "@")
		if seen[strings.ToLower(name)] {
			continue
		}
		if !reBotUsername.MatchString(name) || !strings.HasSuffix(strings.ToLower(name), "bot") {
			return Found{}, fmt.Errorf("%q cannot be a bot username", name)
		}
		seen[strings.ToLower(name)] = true
		names = append(names, name)
	}
	if len(names) < 1 || len(names)+len(o.Bots) > MaxBots {
		return Found{}, fmt.Errorf("choose between 1 and %d bots", MaxBots)
	}
	found := Found{
		ChannelID: o.ChannelID, Title: strings.TrimSpace(o.Title),
		Tokens: append([]string{}, o.Tokens...), Bots: append([]string{}, o.Bots...),
	}
	val, err := r.S.Run(ctx, func(ctx context.Context, api *tg.Client) (any, error) {
		return tguser.ResolveChannelInput(ctx, api, strconv.FormatInt(o.ChannelID, 10))
	})
	if err != nil {
		return found, err
	}
	ch := val.(*tg.Channel)
	if found.Title == "" {
		found.Title = ch.Title
	}
	have := map[string]bool{}
	for _, b := range found.Bots {
		have[strings.ToLower(b)] = true
	}
	made := 0
	for _, name := range names {
		if have[strings.ToLower(name)] {
			continue
		}
		if made > 0 {
			if err := sleep(ctx, r.Pause); err != nil {
				return found, err
			}
		}
		made++
		replacing := fmt.Sprintf("Replacing the token of @%s", name)
		progress(replacing, "wait")
		bot, err := r.revoke(ctx, name, progress)
		if err != nil {
			progress(replacing, "bad")
			return found, err
		}
		progress(fmt.Sprintf("New token for @%s", bot.Username), "ok")
		if err := r.inlineOn(ctx, bot.Username, progress); err != nil {
			progress("Could not turn on inline search: "+err.Error(), "bad")
		} else {
			progress("Inline search on", "ok")
		}
		found.Tokens = append(found.Tokens, bot.Token)
		found.Bots = append(found.Bots, bot.Username)
		admin := fmt.Sprintf("Making @%s an admin", bot.Username)
		progress(admin, "wait")
		if err := r.promote(ctx, Created{ID: ch.ID, AccessHash: ch.AccessHash, Title: ch.Title}, bot.Username); err != nil {
			progress(admin, "bad")
			return found, err
		}
		progress(fmt.Sprintf("@%s is an admin", bot.Username), "ok")
	}
	return found, nil
}

// newBot makes one bot and waits out a rate limit once.
func (r *Runner) archive(ctx context.Context, id, hash int64) error {
	_, err := r.S.Run(ctx, func(ctx context.Context, api *tg.Client) (any, error) {
		return nil, ArchiveChannel(ctx, api, id, hash)
	})
	return err
}

func (r *Runner) mute(ctx context.Context, id, hash int64) error {
	_, err := r.S.Run(ctx, func(ctx context.Context, api *tg.Client) (any, error) {
		return nil, MuteChannel(ctx, api, id, hash)
	})
	return err
}

func (r *Runner) newBot(ctx context.Context, name string, progress Step) (Bot, error) {
	val, err := r.once(ctx, progress, func(ctx context.Context, api *tg.Client) (any, error) {
		chat, err := newBotFatherChat(ctx, api)
		if err != nil {
			return nil, err
		}
		return NewBot(ctx, chat, name, func(int) string { return username() })
	})
	if err != nil {
		return Bot{}, err
	}
	bot := val.(Bot)
	if progress == nil {
		progress = func(string, string) {}
	}
	if err := r.botTalkOn(ctx, bot.Username, progress); err != nil {
		progress("Could not turn on bot-to-bot mode: "+err.Error(), "bad")
	} else {
		progress("Bot-to-bot mode on", "ok")
	}
	if err := r.inlineOn(ctx, bot.Username, progress); err != nil {
		progress("Could not turn on inline search: "+err.Error(), "bad")
	} else {
		progress("Inline search on", "ok")
	}
	return bot, nil
}

// EnableInline turns on inline mode for one bot. A bot of someone else gives ErrNotOwner, and
// @BotFather is not asked about it.
func (r *Runner) EnableInline(ctx context.Context, username string) error {
	return r.ifOwned(ctx, username, r.inlineOn)
}

// AllowBotTalk turns on Bot-to-Bot Communication Mode for one bot. A bot of someone else gives
// ErrNotOwner, and @BotFather is not asked about it.
func (r *Runner) AllowBotTalk(ctx context.Context, username string) error {
	return r.ifOwned(ctx, username, r.botTalkOn)
}

func (r *Runner) ifOwned(ctx context.Context, username string, turnOn func(context.Context, string, Step) error) error {
	if r == nil || r.S == nil {
		return errors.New("no signed-in account")
	}
	bot, err := r.S.Run(ctx, func(ctx context.Context, api *tg.Client) (any, error) {
		return ResolveBot(ctx, api, username)
	})
	if err != nil {
		return err
	}
	if bot.(BotUser).Foreign {
		return ErrNotOwner
	}
	return turnOn(ctx, username, nil)
}

func (r *Runner) inlineOn(ctx context.Context, username string, progress Step) error {
	return r.withBotFather(ctx, progress, func(ctx context.Context, chat *botFatherChat) error {
		return EnableInline(ctx, chat, username, DefaultInlinePlaceholder)
	})
}

func (r *Runner) botTalkOn(ctx context.Context, username string, progress Step) error {
	return r.withBotFather(ctx, progress, func(ctx context.Context, chat *botFatherChat) error {
		return EnableBotToBot(ctx, chat, username)
	})
}

// withBotFather runs one conversation and waits out a rate limit once.
func (r *Runner) withBotFather(ctx context.Context, progress Step, talk func(context.Context, *botFatherChat) error) error {
	_, err := r.once(ctx, progress, func(ctx context.Context, api *tg.Client) (any, error) {
		chat, err := newBotFatherChat(ctx, api)
		if err != nil {
			return nil, err
		}
		return nil, talk(ctx, chat)
	})
	return err
}

func (r *Runner) revoke(ctx context.Context, username string, progress Step) (Bot, error) {
	val, err := r.once(ctx, progress, func(ctx context.Context, api *tg.Client) (any, error) {
		chat, err := newBotFatherChat(ctx, api)
		if err != nil {
			return nil, err
		}
		return Revoke(ctx, chat, username)
	})
	if err != nil {
		return Bot{}, err
	}
	return val.(Bot), nil
}

// Owned lists the bots of the account. It returns ErrNotOwner when there are none.
func (r *Runner) Owned(ctx context.Context) ([]OwnedBot, error) {
	val, err := r.talk(ctx, func(ctx context.Context, api *tg.Client) (any, error) {
		chat, err := newBotFatherChat(ctx, api)
		if err != nil {
			return nil, err
		}
		return ListBots(ctx, chat)
	})
	if err != nil {
		return nil, err
	}
	return val.([]OwnedBot), nil
}

// once runs fn and, if BotFather asked for a short pause, waits and tries a second time.
func (r *Runner) once(ctx context.Context, progress Step, fn func(context.Context, *tg.Client) (any, error)) (any, error) {
	if progress == nil {
		progress = func(string, string) {}
	}
	for try := 0; ; try++ {
		val, err := r.talk(ctx, fn)
		var rl *RateLimitError
		if errors.As(err, &rl) && try == 0 && rl.Wait <= 5*time.Minute {
			progress(fmt.Sprintf("@BotFather asked to wait %d seconds", int(rl.Wait.Seconds())), "wait")
			if err := sleep(ctx, rl.Wait+2*time.Second); err != nil {
				return nil, err
			}
			continue
		}
		return val, err
	}
}

// fatherTalk lets one conversation with @BotFather run at a time. A second one would send /cancel
// into the middle of the first.
var fatherTalk = make(chan struct{}, 1)

func (r *Runner) talk(ctx context.Context, fn func(context.Context, *tg.Client) (any, error)) (any, error) {
	select {
	case fatherTalk <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-fatherTalk }()
	return r.S.Run(ctx, fn)
}

func excludeOwned(owned []OwnedBot, have []string) []OwnedBot {
	skip := map[string]bool{}
	for _, b := range have {
		skip[strings.ToLower(b)] = true
	}
	var out []OwnedBot
	for _, b := range owned {
		if !skip[strings.ToLower(b.Username)] {
			out = append(out, b)
		}
	}
	return out
}

func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

// slug keeps the letters and digits of a title for use inside a channel username.
func slug(title string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(title) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
		if b.Len() >= 10 {
			break
		}
	}
	if b.Len() == 0 {
		return "library"
	}
	if c := b.String()[0]; c >= '0' && c <= '9' {
		return "l" + b.String()
	}
	return b.String()
}

// botName is the name shown on the bot. It shares nothing with the channel title.
func botName() string {
	const letters = "abcdefghijklmnopqrstuvwxyz"
	var raw [12]byte
	_, _ = rand.Read(raw[:])
	n := 6 + int(raw[0])%5
	out := make([]byte, n)
	out[0] = letters[int(raw[1])%len(letters)] - ('a' - 'A')
	for i := 1; i < n; i++ {
		out[i] = letters[int(raw[i+1])%len(letters)]
	}
	return string(out)
}

// username builds a bot username that is random from the first character and ends in "bot".
// The channel title is not used, so the bots share no prefix.
func username() string {
	const letters = "abcdefghijklmnopqrstuvwxyz"
	const rest = "abcdefghijklmnopqrstuvwxyz0123456789"
	var raw [16]byte
	_, _ = rand.Read(raw[:])
	// 8–12 characters, then the "bot" ending Telegram requires.
	n := 8 + int(raw[0])%5
	out := make([]byte, n+3)
	out[0] = letters[int(raw[1])%len(letters)]
	for i := 1; i < n; i++ {
		out[i] = rest[int(raw[i+1])%len(rest)]
	}
	copy(out[n:], "bot")
	return string(out)
}
