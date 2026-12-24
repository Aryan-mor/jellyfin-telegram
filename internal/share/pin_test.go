package share

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"

	"github.com/gotd/td/tg"

	"github.com/Aryan-mor/kino/internal/tguser"
)

func TestAJobIsPinnedToTheAccountWithTheMostRights(t *testing.T) {
	const stranger = int64(5)
	for name, tc := range map[string]struct {
		in      []int64
		guest   role
		channel string
		want    int64
	}{
		"the owner":                    {in: []int64{guest, owner}, guest: rolePartner, channel: "1234567", want: owner},
		"a partner before a member":    {in: []int64{stranger, guest}, guest: rolePartner, channel: "-1001234567", want: guest},
		"a member before a stranger":   {in: []int64{stranger, guest}, channel: "https://t.me/c/1234567/1", want: guest},
		"anyone when nobody is inside": {in: []int64{stranger, 6}, channel: "1234567", want: stranger},
		"anyone without a channel":     {in: []int64{guest, owner}, want: owner},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld()
			w.members[library][guest] = tc.guest
			ctx, err := Pin(t.Context(), accounts{w, tc.in}, tc.channel)
			if err != nil || tguser.UserOf(ctx) != tc.want {
				t.Fatalf("pinned to %d, want %d, err %v", tguser.UserOf(ctx), tc.want, err)
			}
		})
	}
}

// counting notes which accounts are asked. The stuck one answers only when the call is given up.
type counting struct {
	accounts
	stuck int64
	asked []int64
}

func (c *counting) Run(ctx context.Context, fn func(context.Context, *tg.Client) (any, error)) (any, error) {
	id := tguser.UserOf(ctx)
	c.asked = append(c.asked, id)
	if id == c.stuck {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return c.accounts.Run(ctx, fn)
}

func TestAPinnedJobKeepsItsAccount(t *testing.T) {
	users := &counting{accounts: accounts{newWorld(), []int64{guest, owner}}}
	ctx, err := Pin(tguser.WithUser(t.Context(), guest), users, "1234567")
	if err != nil || tguser.UserOf(ctx) != guest || len(users.asked) != 0 {
		t.Fatalf("pinned to %d after asking %v, err %v", tguser.UserOf(ctx), users.asked, err)
	}
}

func TestASingleAccountIsUsedWithoutAsking(t *testing.T) {
	users := &counting{accounts: accounts{newWorld(), []int64{guest}}}
	ctx, err := Pin(t.Context(), users, "1234567")
	if err != nil || tguser.UserOf(ctx) != guest || len(users.asked) != 0 {
		t.Fatalf("pinned to %d after asking %v, err %v", tguser.UserOf(ctx), users.asked, err)
	}
	if _, err := Pin(t.Context(), accounts{newWorld(), nil}, "1234567"); err == nil {
		t.Fatal("a job was pinned without an account")
	}
}

func TestAnAccountThatDoesNotAnswerIsPassedOverOnlyForOneWithTheRights(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newWorld()
		w.members[library][guest] = rolePartner
		users := &counting{accounts: accounts{w, []int64{owner, guest}}, stuck: owner}
		ctx, err := Pin(t.Context(), users, "1234567")
		if err != nil || ctx.Err() != nil || tguser.UserOf(ctx) != guest {
			t.Fatalf("pinned to %d, err %v", tguser.UserOf(ctx), err)
		}
		w.members[library][guest] = roleNone
		if _, err := Pin(t.Context(), users, "1234567"); !errors.Is(err, errBusy) {
			t.Fatalf("a plain member took the job of a busy owner, err %v", err)
		}
	})
}
