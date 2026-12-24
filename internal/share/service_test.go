package share

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"

	"github.com/Aryan-mor/kino/internal/tgsetup"
	"github.com/Aryan-mor/kino/internal/tguser"
)

const (
	library = int64(1234567)
	copies  = int64(2345678)
	videos  = int64(3456789)

	owner = int64(10)
	guest = int64(20)

	botFather = int64(93372553)
)

// world is a small Telegram: who is in which channel with what role, and who owns which bot.
type world struct {
	members map[int64]map[int64]role // channel, then person
	admins  map[int64][]int64        // the bots that are admins of a channel
	bots    map[string]int64
	owners  map[int64]int64 // bot, then its owner
	// fresh is an account that Telegram does not let add admins yet.
	fresh   int64
	invites map[string]int64
	// father is what BotFather said last, and asked is what it waits for.
	father, asked string
	// maxNew is how many bots BotFather makes before it asks for a long pause. Zero is no limit.
	maxNew, made int
}

func newWorld() *world {
	return &world{
		members: map[int64]map[int64]role{
			library: {owner: roleOwner}, copies: {owner: roleOwner}, videos: {owner: roleOwner},
		},
		admins:  map[int64][]int64{library: {100}},
		bots:    map[string]int64{"old_bot": 100, "first_bot": 201, "second_bot": 202},
		owners:  map[int64]int64{100: owner, 201: guest, 202: guest},
		invites: map[string]int64{},
	}
}

// hash is the access hash one account has for something. Telegram refuses the hash of another.
func hash(self, id int64) int64 { return self*1_000_000_000 + id }

// connection is the world as one account reaches it.
type connection struct {
	*world
	self int64
}

func answer(out bin.Decoder, reply bin.Encoder) error {
	var b bin.Buffer
	if err := reply.Encode(&b); err != nil {
		return err
	}
	return out.Decode(&b)
}

func rights(r role) tg.ChatAdminRights {
	if r == rolePartner {
		return partnerRights()
	}
	return tg.ChatAdminRights{PostMessages: true}
}

func participant(id int64, r role) tg.ChannelParticipantClass {
	switch r {
	case roleOwner:
		return &tg.ChannelParticipantCreator{UserID: id}
	case rolePartner:
		return &tg.ChannelParticipantAdmin{UserID: id, AdminRights: rights(r)}
	default:
		return &tg.ChannelParticipant{UserID: id}
	}
}

func (c connection) channel(in tg.InputChannelClass) (int64, error) {
	ch, ok := in.(*tg.InputChannel)
	if !ok || ch.AccessHash != hash(c.self, ch.ChannelID) {
		return 0, fmt.Errorf("account %d used a foreign channel hash", c.self)
	}
	return ch.ChannelID, nil
}

func (c connection) Invoke(_ context.Context, in bin.Encoder, out bin.Decoder) error {
	switch req := in.(type) {
	case *tg.MessagesGetDialogsRequest:
		var chats []tg.ChatClass
		for id, people := range c.members {
			if _, in := people[c.self]; in {
				ch := &tg.Channel{ID: id, Title: "Channel", Photo: &tg.ChatPhotoEmpty{}}
				ch.SetAccessHash(hash(c.self, id))
				chats = append(chats, ch)
			}
		}
		return answer(out, &tg.MessagesDialogs{Chats: chats})
	case *tg.ChannelsGetParticipantRequest:
		id, err := c.channel(req.Channel)
		if err != nil {
			return err
		}
		return answer(out, &tg.ChannelsChannelParticipant{Participant: participant(c.self, c.members[id][c.self])})
	case *tg.ChannelsGetParticipantsRequest:
		return c.participants(req, out)
	case *tg.MessagesExportChatInviteRequest:
		id := req.Peer.(*tg.InputPeerChannel).ChannelID
		link := fmt.Sprintf("code%d", len(c.invites))
		c.invites[link] = id
		if req.UsageLimit != 1 || req.ExpireDate == 0 {
			return errors.New("the link would work for more than one person")
		}
		return answer(out, &tg.ChatInviteExported{Link: "https://t.me/+" + link})
	case *tg.MessagesImportChatInviteRequest:
		id, ok := c.invites[req.Hash]
		if !ok {
			return tgerr.New(400, "INVITE_HASH_EXPIRED")
		}
		if _, in := c.members[id][c.self]; in {
			return tgerr.New(400, "USER_ALREADY_PARTICIPANT")
		}
		c.members[id][c.self] = roleNone
		return answer(out, &tg.MessagesChatInviteJoinResultOk{Updates: &tg.Updates{}})
	case *tg.ChannelsEditAdminRequest:
		return c.editAdmin(req, out)
	case *tg.ContactsResolveUsernameRequest:
		id := c.bots[req.Username]
		if req.Username == "BotFather" {
			id = botFather
		}
		return answer(out, &tg.ContactsResolvedPeer{
			Peer: &tg.PeerUser{UserID: id}, Users: []tg.UserClass{c.user(id, req.Username, true)},
		})
	case *tg.MessagesSendMessageRequest:
		c.father = c.botFather(req.Message)
		return answer(out, &tg.UpdateShortSentMessage{ID: 1})
	case *tg.MessagesGetHistoryRequest:
		return answer(out, &tg.MessagesMessages{Messages: []tg.MessageClass{
			&tg.Message{ID: 2, PeerID: &tg.PeerUser{UserID: botFather}, Message: c.father},
		}})
	}
	return fmt.Errorf("unexpected request %T", in)
}

// botFather answers one message.
func (c connection) botFather(text string) string {
	asked := c.asked
	c.asked = ""
	id, known := c.bots[strings.TrimPrefix(text, "@")]
	switch {
	case text == "/mybots":
		return "Choose a bot: @first_bot @second_bot"
	case text == "/newbot" && c.maxNew > 0 && c.made == c.maxNew:
		return "Sorry, too many attempts. Please try again in 36000 seconds."
	case text == "/newbot":
		c.asked = "name"
		return "Alright, a new bot. How are we going to call it?"
	case asked == "name":
		c.asked = "username"
		return "Good. Now let's choose a username for your bot. It must end in `bot`."
	case asked == "username":
		c.made++
		id = int64(300 + c.made)
		c.bots[text], c.owners[id] = id, c.self
		return "Done! Use this token: " + token(id)
	case known && c.owners[id] == c.self:
		return token(id)
	case known:
		return "Invalid bot selected."
	}
	return "OK"
}

func token(bot int64) string { return fmt.Sprintf("%09d:%s", bot, strings.Repeat("a", 35)) }

func (c connection) user(id int64, name string, bot bool) *tg.User {
	u := &tg.User{ID: id, Bot: bot, Self: id == c.self}
	u.SetAccessHash(hash(c.self, id))
	u.SetUsername(name)
	return u
}

func (c connection) participants(req *tg.ChannelsGetParticipantsRequest, out bin.Decoder) error {
	id, err := c.channel(req.Channel)
	if err != nil {
		return err
	}
	list := &tg.ChannelsChannelParticipants{}
	for person, r := range c.members[id] {
		list.Participants = append(list.Participants, participant(person, r))
		list.Users = append(list.Users, c.user(person, fmt.Sprintf("person%d", person), false))
	}
	for name, bot := range c.bots {
		if slices.Contains(c.admins[id], bot) {
			list.Users = append(list.Users, c.user(bot, name, true))
		}
	}
	return answer(out, list)
}

func (c connection) editAdmin(req *tg.ChannelsEditAdminRequest, out bin.Decoder) error {
	id, err := c.channel(req.Channel)
	if err != nil {
		return err
	}
	if c.self == c.fresh {
		return tgerr.New(406, "FRESH_CHANGE_ADMINS_FORBIDDEN")
	}
	user := req.UserID.(*tg.InputUser)
	if user.AccessHash != hash(c.self, user.UserID) {
		return errors.New("foreign user hash")
	}
	if _, person := c.members[id][user.UserID]; person {
		if !isPartner(req.AdminRights) {
			return errors.New("the person got too few rights")
		}
		c.members[id][user.UserID] = rolePartner
	} else {
		if req.AdminRights.AddAdmins {
			return errors.New("a bot must not add admins")
		}
		c.admins[id] = append(c.admins[id], user.UserID)
	}
	return answer(out, &tg.Updates{})
}

// accounts are the signed-in accounts of the installation.
type accounts struct {
	*world
	in []int64
}

func (a accounts) Views() []tguser.View {
	var out []tguser.View
	for _, id := range a.in {
		out = append(out, tguser.View{UserID: id, Connected: true})
	}
	return out
}

func (a accounts) Run(ctx context.Context, fn func(context.Context, *tg.Client) (any, error)) (any, error) {
	id := tguser.UserOf(ctx)
	if !slices.Contains(a.in, id) {
		return nil, fmt.Errorf("account %d is not signed in", id)
	}
	return fn(ctx, a.client(id))
}

func (w *world) client(id int64) *tg.Client { return tg.NewClient(connection{w, id}) }

func serviceOn(w *world, in ...int64) *Service {
	return &Service{Accounts: accounts{w, in}, Main: library}
}

func quiet(string, string) {}

func TestANewAccountIsLetInWhileItSignsIn(t *testing.T) {
	w := newWorld()
	if isOwner, err := serviceOn(w, owner).Welcome(t.Context(), w.client(guest), guest); err != nil || isOwner {
		t.Fatal(isOwner, err)
	}
	if w.members[library][guest] != rolePartner {
		t.Fatalf("the new account has role %v", w.members[library][guest])
	}
	// A second try finds everything done.
	if isOwner, err := serviceOn(w, owner).Welcome(t.Context(), w.client(guest), guest); err != nil || isOwner {
		t.Fatal(isOwner, err)
	}
}

func TestOnlyAnAccountWithTheRightsCanShare(t *testing.T) {
	w := newWorld()
	w.members[library][guest] = roleNone
	if _, err := serviceOn(w, guest).Invite(t.Context()); !errors.Is(err, errNoHost) {
		t.Fatalf("err = %v", err)
	}
	got, err := serviceOn(w, guest, owner).Invite(t.Context())
	if err != nil || got.Channel != "https://t.me/c/1234567/1" || inviteHash(got.Link) == "" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestSomeoneWhoJoinedCanBeGivenAccess(t *testing.T) {
	w := newWorld()
	s := serviceOn(w, owner)
	if err := s.Admit(t.Context(), guest); err == nil {
		t.Fatal("a person outside the channel was given access")
	}
	w.members[library][guest] = roleNone
	people, err := s.Members(t.Context())
	if err != nil || len(people) != 1 || people[0].UserID != guest || people[0].Partner {
		t.Fatalf("%+v %v", people, err)
	}
	if err := s.Admit(t.Context(), guest); err != nil {
		t.Fatal(err)
	}
	if err := s.AddBots(t.Context(), []string{"first_bot"}); err != nil {
		t.Fatal(err)
	}
	if w.members[library][guest] != rolePartner || !slices.Contains(w.admins[library], 201) {
		t.Fatalf("members %v, bots %v", w.members[library], w.admins[library])
	}
}

func TestASwitchTakesTheNewBotsAndLetsTheOldAccountAddThem(t *testing.T) {
	t.Parallel()
	w := newWorld()
	w.members[library][guest] = rolePartner
	w.admins[library] = []int64{100, 201, 202}
	w.fresh = guest
	found, err := serviceOn(w, guest, owner).Switch(t.Context(), Move{To: guest, Bots: 2}, []Channel{
		{ID: copies, Title: "Films"}, {ID: videos, Title: "Home videos", BotsOnly: true},
	}, quiet)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(found.Tokens)
	if !slices.Equal(found.Tokens, []string{token(201), token(202)}) {
		t.Fatalf("tokens = %v", found.Tokens)
	}
	if w.members[copies][guest] != rolePartner || len(w.admins[copies]) != 2 {
		t.Fatalf("the mirror has %v and bots %v", w.members[copies], w.admins[copies])
	}
	if _, in := w.members[videos][guest]; in || len(w.admins[videos]) != 2 {
		t.Fatalf("home videos have %v and bots %v", w.members[videos], w.admins[videos])
	}
}

func TestASwitchMakesTheMissingBots(t *testing.T) {
	for name, tc := range map[string]struct {
		in           []int64
		want, maxNew int
		made, admins int
		fails        bool
	}{
		"the old account adds them":             {in: []int64{guest, owner}, want: 3, made: 3, admins: 3},
		"BotFather stops after enough":          {in: []int64{guest, owner}, want: 4, maxNew: 2, made: 2, admins: 2},
		"BotFather stops too early":             {in: []int64{guest, owner}, want: 4, maxNew: 1, made: 1, admins: 1, fails: true},
		"a new admin alone stops after one bot": {in: []int64{guest}, want: 3, made: 1, fails: true},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w := newWorld()
				w.members[library][guest] = rolePartner
				w.admins[library] = nil
				w.fresh, w.maxNew = guest, tc.maxNew
				found, err := serviceOn(w, tc.in...).Switch(t.Context(), Move{To: guest, Bots: tc.want}, nil, quiet)
				if (err != nil) != tc.fails {
					t.Fatalf("err = %v", err)
				}
				if w.made != tc.made || len(w.admins[library]) != tc.admins {
					t.Fatalf("made %d bots, admins %v", w.made, w.admins[library])
				}
				if !tc.fails && len(found.Tokens) != tc.made {
					t.Fatalf("tokens = %v", found.Tokens)
				}
			})
		})
	}
}

func TestASwitchNeedsEnoughBots(t *testing.T) {
	if _, err := serviceOn(newWorld(), owner).Switch(t.Context(), Move{To: guest, Bots: 1}, nil, quiet); err == nil {
		t.Fatal("one bot was accepted")
	}
}

func TestInviteHashReadsBothKindsOfLink(t *testing.T) {
	for link, want := range map[string]string{
		"https://t.me/+AbC_1": "AbC_1", "https://t.me/joinchat/AbC": "AbC", "https://t.me/name": "",
	} {
		if got := inviteHash(link); got != want {
			t.Errorf("%s: %q", link, got)
		}
	}
}

func TestASwitchTakesTheChosenBots(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newWorld()
		w.members[library][guest] = rolePartner
		w.admins[library] = []int64{100, 201}
		w.fresh = guest
		s := serviceOn(w, guest, owner)
		own, err := s.OwnBots(t.Context(), guest)
		if err != nil || len(own) != 2 || !own[0].InChannel || own[1].InChannel {
			t.Fatalf("%+v %v", own, err)
		}
		found, err := s.Switch(t.Context(), Move{To: guest, Bots: 3, Reuse: []string{"second_bot"}}, nil, quiet)
		if err != nil {
			t.Fatal(err)
		}
		if w.made != 1 || len(found.Tokens) != 3 || !slices.Contains(found.Tokens, token(202)) {
			t.Fatalf("made %d, tokens %v", w.made, found.Tokens)
		}
	})
}

func TestTheOwnerCanSignInAgainWhenNobodyElseCanHelp(t *testing.T) {
	w := newWorld()
	w.members[library][guest] = roleNone
	if isOwner, err := serviceOn(w, guest).Welcome(t.Context(), w.client(owner), owner); err != nil || !isOwner {
		t.Fatal(isOwner, err)
	}
}

func TestTooManyChosenBotsChangeNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newWorld()
		w.members[library][guest] = rolePartner
		var chosen []string
		for i := range tgsetup.MaxBots + 1 {
			chosen = append(chosen, fmt.Sprintf("spare%d_bot", i))
		}
		before := len(w.admins[library])
		_, err := serviceOn(w, guest, owner).Switch(t.Context(), Move{To: guest, Bots: 2, Reuse: chosen}, nil, quiet)
		if err == nil || len(w.admins[library]) != before {
			t.Fatalf("err %v, admins %v", err, w.admins[library])
		}
	})
}
