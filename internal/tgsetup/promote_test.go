package tgsetup

import (
	"context"
	"strings"
	"testing"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/tg"
)

// promoter is an account that finds the channel under its own access hash.
type promoter struct {
	hash int64
	got  *tg.ChannelsEditAdminRequest
}

func (p *promoter) Run(ctx context.Context, fn func(context.Context, *tg.Client) (any, error)) (any, error) {
	return fn(ctx, tg.NewClient(p))
}

func (p *promoter) Invoke(_ context.Context, in bin.Encoder, out bin.Decoder) error {
	var reply bin.Encoder = &tg.Updates{}
	switch req := in.(type) {
	case *tg.MessagesGetDialogsRequest:
		ch := &tg.Channel{ID: 1234567, Photo: &tg.ChatPhotoEmpty{}}
		ch.SetAccessHash(p.hash)
		reply = &tg.MessagesDialogs{Chats: []tg.ChatClass{ch}}
	case *tg.ContactsResolveUsernameRequest:
		reply = &tg.ContactsResolvedPeer{Peer: &tg.PeerUser{UserID: 5}, Users: []tg.UserClass{&tg.User{ID: 5, Bot: true}}}
	case *tg.ChannelsEditAdminRequest:
		p.got = req
	}
	var b bin.Buffer
	if err := reply.Encode(&b); err != nil {
		return err
	}
	return out.Decode(&b)
}

func TestThePromoterMakesTheBotsAdminsWithItsOwnHash(t *testing.T) {
	maker, old := &promoter{hash: 1}, &promoter{hash: 2}
	ch := Created{ID: 1234567, AccessHash: 1}
	if err := (&Runner{S: maker, Promoter: old}).promote(t.Context(), ch, "a_bot"); err != nil {
		t.Fatal(err)
	}
	if maker.got != nil || old.got == nil || old.got.Channel.(*tg.InputChannel).AccessHash != 2 {
		t.Fatalf("the maker sent %+v, the promoter %+v", maker.got, old.got)
	}
	if err := (&Runner{S: maker}).promote(t.Context(), ch, "a_bot"); err != nil {
		t.Fatal(err)
	}
	if maker.got == nil {
		t.Fatal("without a promoter the maker must do it")
	}
}

func TestBotsThatWaitForTheOwnerAreAnError(t *testing.T) {
	if err := (Found{Bots: []string{"a_bot"}}).WaitingError(); err != nil {
		t.Fatal(err)
	}
	err := Found{Bots: []string{"a_bot", "b_bot"}, Waiting: []string{"b_bot"}}.WaitingError()
	if err == nil || !strings.Contains(err.Error(), "@b_bot") || strings.Contains(err.Error(), "@a_bot") {
		t.Fatalf("err = %v", err)
	}
}
