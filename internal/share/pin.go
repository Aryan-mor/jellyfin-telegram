package share

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"

	"github.com/Aryan-mor/kino/internal/tguser"
)

// askLimit is how long one account may take to tell its role. One that sits out a flood rest must
// not hold up a job that another account can do.
const askLimit = 20 * time.Second

var errBusy = errors.New("the account that may own the channel is busy with Telegram. Try again in a few minutes")

// Pin chooses the account for a job of several steps, and returns a context on which every step
// runs on it. A bot belongs to the account that made it, and an access hash works only for the
// account that read it, so a job must not change accounts on the way.
//
// A context that is already pinned stays as it is, so a job can call a step that pins for itself.
// Otherwise it takes the account with the most rights in the channel. channel is what a person may
// type, and empty when there is none yet. When no account has the rights, Telegram refuses the step
// itself, but an account that is only busy is an error here, before a bot is made on the wrong one.
func Pin(ctx context.Context, users Accounts, channel string) (context.Context, error) {
	if tguser.UserOf(ctx) != 0 {
		return ctx, nil
	}
	ids := connected(users)
	if len(ids) == 0 {
		return nil, errors.New("no account is signed in")
	}
	if len(ids) == 1 || strings.TrimSpace(channel) == "" {
		return tguser.WithUser(ctx, ids[0]), nil
	}
	best, err := mostRights(ctx, users, ids, channel)
	if err != nil {
		return nil, err
	}
	return tguser.WithUser(ctx, best), nil
}

func mostRights(ctx context.Context, users Accounts, ids []int64, channel string) (int64, error) {
	// An account that is not in the channel comes after a plain member.
	const outside = roleNone - 1
	best, bestRole, busy := ids[0], outside, false
	for _, id := range ids {
		has, err := askRole(ctx, account{tguser.Account{Of: users, ID: id}}, channel)
		switch {
		case err != nil:
			busy = busy || isBusy(err)
		case has == roleOwner:
			return id, nil
		case has > bestRole:
			best, bestRole = id, has
		}
	}
	if busy && bestRole <= roleNone {
		return 0, errBusy
	}
	return best, nil
}

func isBusy(err error) bool {
	_, flood := tgerr.AsFloodWait(err)
	return flood || errors.Is(err, context.DeadlineExceeded)
}

func askRole(ctx context.Context, a account, channel string) (role, error) {
	ctx, cancel := context.WithTimeout(ctx, askLimit)
	defer cancel()
	has, err := a.Run(ctx, func(ctx context.Context, api *tg.Client) (any, error) {
		ch, err := tguser.ResolveChannelInput(ctx, api, channel)
		if err != nil {
			return nil, err
		}
		return ownRole(ctx, api, ch)
	})
	if err != nil {
		return roleNone, err
	}
	return has.(role), nil
}

// connected lists the accounts that can work now, always in the same order.
func connected(users Accounts) []int64 {
	var ids []int64
	for _, v := range users.Views() {
		if v.Connected {
			ids = append(ids, v.UserID)
		}
	}
	slices.Sort(ids)
	return ids
}
