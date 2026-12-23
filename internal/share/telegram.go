package share

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
)

// memberLimit is the most people one call to Telegram lists. The newest come first.
const memberLimit = 200

// partnerRights are what an account needs to run a library of its own on the channel: post, tidy
// up, and add its bots.
func partnerRights() tg.ChatAdminRights {
	return tg.ChatAdminRights{
		PostMessages: true, EditMessages: true, DeleteMessages: true, InviteUsers: true, AddAdmins: true,
	}
}

func isPartner(have tg.ChatAdminRights) bool {
	return have.PostMessages && have.EditMessages && have.DeleteMessages && have.InviteUsers && have.AddAdmins
}

// Member is a person in the channel. Bots are left out.
type Member struct {
	UserID   int64  `json:"user_id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	// Partner means the person can already run a library of their own on the channel.
	Partner bool `json:"partner"`

	accessHash int64
}

// role is what an account may do for others in the channel. A higher one is the better host.
type role int

const (
	roleNone role = iota
	rolePartner
	roleOwner
)

// ownRole reads the role of this account.
func ownRole(ctx context.Context, api *tg.Client, ch *tg.Channel) (role, error) {
	res, err := api.ChannelsGetParticipant(ctx, &tg.ChannelsGetParticipantRequest{
		Channel: ch.AsInput(), Participant: &tg.InputPeerSelf{},
	})
	if err != nil {
		return roleNone, fmt.Errorf("read the rights in the channel: %w", err)
	}
	return roleOf(res.Participant), nil
}

func roleOf(p tg.ChannelParticipantClass) role {
	switch p := p.(type) {
	case *tg.ChannelParticipantCreator:
		return roleOwner
	case *tg.ChannelParticipantAdmin:
		if isPartner(p.AdminRights) {
			return rolePartner
		}
	}
	return roleNone
}

func participantID(p tg.ChannelParticipantClass) int64 {
	switch p := p.(type) {
	case *tg.ChannelParticipantCreator:
		return p.UserID
	case *tg.ChannelParticipantAdmin:
		return p.UserID
	default:
		return 0
	}
}

// invite makes a link that lets one person in.
func invite(ctx context.Context, api *tg.Client, ch *tg.Channel, valid time.Duration) (string, error) {
	req := &tg.MessagesExportChatInviteRequest{Peer: ch.AsInputPeer()}
	req.SetUsageLimit(1)
	req.SetExpireDate(int(time.Now().Add(valid).Unix()))
	res, err := api.MessagesExportChatInvite(ctx, req)
	if err != nil {
		return "", fmt.Errorf("make the invite link: %w", err)
	}
	link, ok := res.(*tg.ChatInviteExported)
	if !ok {
		return "", errors.New("Telegram did not return an invite link")
	}
	return link.Link, nil
}

// inviteHash is the part of a link such as https://t.me/+AbCd that Telegram asks for.
func inviteHash(link string) string {
	_, hash, found := strings.Cut(link, "/joinchat/")
	if !found {
		_, hash, _ = strings.Cut(link, "/+")
	}
	return hash
}

// join takes the account into the channel behind the link.
func join(ctx context.Context, api *tg.Client, link string) error {
	hash := inviteHash(link)
	if hash == "" {
		return errors.New("Telegram returned an invite link this version does not know")
	}
	res, err := api.MessagesImportChatInvite(ctx, hash)
	if tgerr.Is(err, "USER_ALREADY_PARTICIPANT") {
		return nil
	}
	if err != nil {
		return fmt.Errorf("join the channel: %w", err)
	}
	if _, ok := res.(*tg.MessagesChatInviteJoinResultOk); !ok {
		return errors.New("Telegram asks for a check before this account can join. Join the channel in the Telegram app")
	}
	return nil
}

func members(ctx context.Context, api *tg.Client, ch *tg.Channel) ([]Member, error) {
	res, err := api.ChannelsGetParticipants(ctx, &tg.ChannelsGetParticipantsRequest{
		Channel: ch.AsInput(), Filter: &tg.ChannelParticipantsRecent{}, Limit: memberLimit,
	})
	if err != nil {
		return nil, fmt.Errorf("list the members: %w", err)
	}
	list, ok := res.(*tg.ChannelsChannelParticipants)
	if !ok {
		return nil, errors.New("Telegram did not list the members")
	}
	partners := map[int64]bool{}
	for _, p := range list.Participants {
		if roleOf(p) != roleNone {
			partners[participantID(p)] = true
		}
	}
	out := []Member{}
	for _, raw := range list.Users {
		u, ok := raw.(*tg.User)
		if !ok || u.Bot || u.Self {
			continue
		}
		out = append(out, Member{
			UserID: u.ID, Name: strings.TrimSpace(u.FirstName + " " + u.LastName), Username: u.Username,
			Partner: partners[u.ID], accessHash: u.AccessHash,
		})
	}
	return out, nil
}

// admit gives a member of the channel the rights of a partner.
func admit(ctx context.Context, api *tg.Client, ch *tg.Channel, userID int64) error {
	people, err := members(ctx, api, ch)
	if err != nil {
		return err
	}
	for _, m := range people {
		if m.UserID != userID {
			continue
		}
		if m.Partner {
			return nil
		}
		_, err := api.ChannelsEditAdmin(ctx, &tg.ChannelsEditAdminRequest{
			Channel:     ch.AsInput(),
			UserID:      &tg.InputUser{UserID: m.UserID, AccessHash: m.accessHash},
			AdminRights: partnerRights(),
		})
		if err != nil {
			return fmt.Errorf("give access to the channel: %w", err)
		}
		return nil
	}
	return errors.New("that person has not joined the channel yet")
}
