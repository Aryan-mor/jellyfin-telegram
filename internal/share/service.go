// Package share lets another Telegram account use the library channel, and moves an installation
// from one account to another. The messages of the channel stay as they are, so the library, the
// users and the watched state do too. Only the bots are made again.
package share

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"github.com/Aryan-mor/kino/internal/tgsetup"
	"github.com/Aryan-mor/kino/internal/tguser"
)

const (
	// linkValid is how long a link for someone else works.
	linkValid = 7 * 24 * time.Hour
	// ownLinkValid is for an account that signs in here and joins at once.
	ownLinkValid = 10 * time.Minute
	// MinBots is the fewest bots a library plays well with.
	MinBots = 2
)

var errNoHost = errors.New("sign in with the Telegram account that owns the channel first. Only the owner can let another account in")

// Accounts are the signed-in Telegram accounts. *tguser.Manager is one.
type Accounts interface {
	Run(ctx context.Context, fn func(context.Context, *tg.Client) (any, error)) (any, error)
	Views() []tguser.View
}

// Channel is a channel the new account needs besides the main one.
type Channel struct {
	ID    int64
	Title string
	// BotsOnly keeps the new account itself out.
	BotsOnly bool
}

// Service shares one library channel.
type Service struct {
	Accounts Accounts
	// Main is the library channel.
	Main int64
	// Pause is how long to wait between two new bots.
	Pause time.Duration
}

// Invitation is what another person needs to use the library.
type Invitation struct {
	Link string `json:"link"`
	// Channel is what they type as their channel in the setup.
	Channel string `json:"channel"`
}

// account is one of the accounts as a session of its own.
type account struct {
	accounts Accounts
	id       int64
}

func (a account) Run(ctx context.Context, fn func(context.Context, *tg.Client) (any, error)) (any, error) {
	return a.accounts.Run(tguser.WithUser(ctx, a.id), fn)
}

func (s *Service) as(id int64) account { return account{s.Accounts, id} }

// inChannel runs fn with the channel as that account sees it.
func (a account) inChannel(ctx context.Context, channel int64, fn func(context.Context, *tg.Client, *tg.Channel) error) error {
	_, err := a.Run(ctx, func(ctx context.Context, api *tg.Client) (any, error) {
		ch, err := tguser.ResolveChannelInput(ctx, api, strconv.FormatInt(channel, 10))
		if err != nil {
			return nil, err
		}
		return nil, fn(ctx, api, ch)
	})
	return err
}

// host finds the account that lets others into the channel: the owner, or else an admin with the
// rights for it. guest is the account it is for, and only acts for itself when nobody else can.
func (s *Service) host(ctx context.Context, guest int64) (account, error) {
	var best account
	var failed error
	bestRole := roleNone
	for _, v := range s.Accounts.Views() {
		if !v.Connected {
			continue
		}
		candidate, has := s.as(v.UserID), roleNone
		err := candidate.inChannel(ctx, s.Main, func(ctx context.Context, api *tg.Client, ch *tg.Channel) (err error) {
			has, err = ownRole(ctx, api, ch)
			return err
		})
		failed = errors.Join(failed, err)
		if has > bestRole || (has == bestRole && best.id == guest) {
			best, bestRole = candidate, has
		}
	}
	switch {
	case bestRole != roleNone:
		return best, nil
	case failed != nil:
		return account{}, failed
	}
	return account{}, errNoHost
}

// Ready reports why nobody here can share the channel, or nil.
func (s *Service) Ready(ctx context.Context) error {
	_, err := s.host(ctx, 0)
	return err
}

// Invite makes a link for one person.
func (s *Service) Invite(ctx context.Context) (Invitation, error) {
	host, err := s.host(ctx, 0)
	if err != nil {
		return Invitation{}, err
	}
	out := Invitation{Channel: fmt.Sprintf("https://t.me/c/%d/1", s.Main)}
	err = host.inChannel(ctx, s.Main, func(ctx context.Context, api *tg.Client, ch *tg.Channel) (err error) {
		out.Link, err = invite(ctx, api, ch, linkValid)
		return err
	})
	return out, err
}

// Members lists the people in the channel, without the account that asks.
func (s *Service) Members(ctx context.Context) ([]Member, error) {
	host, err := s.host(ctx, 0)
	if err != nil {
		return nil, err
	}
	var out []Member
	err = host.inChannel(ctx, s.Main, func(ctx context.Context, api *tg.Client, ch *tg.Channel) (err error) {
		out, err = members(ctx, api, ch)
		return err
	})
	return out, err
}

// Admit lets a member of the channel run a library of their own on it.
func (s *Service) Admit(ctx context.Context, userID int64) error {
	host, err := s.host(ctx, userID)
	if err != nil {
		return err
	}
	return host.inChannel(ctx, s.Main, func(ctx context.Context, api *tg.Client, ch *tg.Channel) error {
		return admit(ctx, api, ch, userID)
	})
}

// AddBots makes the bots of another person admins of the channel.
func (s *Service) AddBots(ctx context.Context, usernames []string) error {
	host, err := s.host(ctx, 0)
	if err != nil {
		return err
	}
	return host.promote(ctx, s.Main, usernames)
}

func (a account) promote(ctx context.Context, channel int64, usernames []string) error {
	return a.inChannel(ctx, channel, func(ctx context.Context, api *tg.Client, ch *tg.Channel) error {
		var failed error
		for _, name := range usernames {
			bot, err := tgsetup.ResolveBot(ctx, api, name)
			if err == nil {
				err = tgsetup.PromoteBot(ctx, api, ch.ID, ch.AccessHash, bot)
			}
			failed = errors.Join(failed, err)
		}
		return failed
	})
}

// Welcome takes an account that is just signing in into the library channel. api is its connection.
func (s *Service) Welcome(ctx context.Context, api *tg.Client, userID int64) error {
	// The sign-in has a time limit, so this must not queue behind the background work.
	ctx = tguser.Prioritise(ctx)
	host, err := s.host(ctx, userID)
	if err != nil {
		return err
	}
	return host.letIn(ctx, s.Main, userID, func(link string) error { return join(ctx, api, link) })
}

func (a account) letIn(ctx context.Context, channel, userID int64, join func(link string) error) error {
	var link string
	err := a.inChannel(ctx, channel, func(ctx context.Context, api *tg.Client, ch *tg.Channel) (err error) {
		link, err = invite(ctx, api, ch, ownLinkValid)
		return err
	})
	if err != nil {
		return err
	}
	if err := join(link); err != nil {
		return err
	}
	return a.inChannel(ctx, channel, func(ctx context.Context, api *tg.Client, ch *tg.Channel) error {
		return admit(ctx, api, ch, userID)
	})
}

// Switch prepares everything the installation needs to run on the account to: its bots, made admins
// of the main channel by the account that shares it, and the same in the other channels. It returns
// the bots only when there are enough of them, so the caller can replace the old ones.
//
// The bots are made admins by the old account, because Telegram does not let a new admin add others.
func (s *Service) Switch(ctx context.Context, to int64, bots int, others []Channel, progress tgsetup.Step) (tgsetup.Found, error) {
	if bots < MinBots || bots > tgsetup.MaxBots {
		return tgsetup.Found{}, fmt.Errorf("choose between %d and %d bots", MinBots, tgsetup.MaxBots)
	}
	progress("Checking both accounts", "wait")
	host, err := s.host(ctx, to)
	if err != nil {
		return tgsetup.Found{}, err
	}
	found, err := s.botsOf(ctx, to, host, bots, progress)
	if err != nil {
		return tgsetup.Found{}, err
	}
	for _, ch := range others {
		// A copy that cannot be prepared does not stop the switch. The library itself works.
		label := fmt.Sprintf("Preparing %q", ch.Title)
		progress(label, "wait")
		if err := s.prepare(ctx, host, to, ch, found.Bots); err != nil {
			progress(label+": "+err.Error(), "bad")
			continue
		}
		progress(fmt.Sprintf("%q is ready", ch.Title), "ok")
	}
	return found, nil
}

// botsOf takes back the bots the account already has in the channel, from an earlier try or an
// earlier switch, and makes the ones that are missing.
func (s *Service) botsOf(ctx context.Context, to int64, host account, bots int, progress tgsetup.Step) (tgsetup.Found, error) {
	runner := &tgsetup.Runner{S: s.as(to), Promoter: host, Pause: s.Pause}
	channel := strconv.FormatInt(s.Main, 10)
	found, err := runner.Existing(ctx, channel)
	if err != nil {
		return tgsetup.Found{}, err
	}
	progress("Both accounts are in the channel", "ok")
	if len(found.Bots) > 0 {
		progress("Already there: @"+strings.Join(found.Bots, " @"), "ok")
	}
	missing := bots - len(found.Tokens)
	if missing <= 0 {
		return found, nil
	}
	made, err := runner.Create(ctx, tgsetup.CreateOptions{Channel: channel, Bots: missing}, progress)
	found.Tokens = append(found.Tokens, made.Tokens...)
	found.Bots = append(found.Bots, made.Bots...)
	if noMoreBots(err) && len(found.Tokens) >= MinBots {
		progress(fmt.Sprintf("%d bots are ready. That is enough to start.", len(found.Tokens)), "ok")
		err = nil
	}
	if tgsetup.IsTooNewAdmin(err) {
		err = errors.New("Telegram does not let this account add bots yet. Sign in the account that owns the channel too, then try again")
	}
	return found, err
}

// noMoreBots reports that BotFather makes no more bots for now. The ones made before it are ready.
func noMoreBots(err error) bool {
	var limit *tgsetup.RateLimitError
	return errors.Is(err, tgsetup.ErrTooManyBots) || errors.As(err, &limit)
}

func (s *Service) prepare(ctx context.Context, host account, to int64, ch Channel, bots []string) error {
	if !ch.BotsOnly && host.id != to {
		err := host.letIn(ctx, ch.ID, to, func(link string) error {
			_, err := s.as(to).Run(ctx, func(ctx context.Context, api *tg.Client) (any, error) {
				return nil, join(ctx, api, link)
			})
			return err
		})
		if err != nil {
			return err
		}
	}
	return host.promote(ctx, ch.ID, bots)
}
