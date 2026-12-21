package botinbox

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// AllowKey is the settings file entry: a comma separated list of Telegram user ids and usernames.
const AllowKey = "BOT_ALLOW"

// allowLimit keeps the list to something a person can look through.
const allowLimit = 100

var (
	reUserID   = regexp.MustCompile(`^[1-9]\d{0,18}$`)
	reUsername = regexp.MustCompile(`^@?([A-Za-z][A-Za-z0-9_]{3,31})$`)
)

// Senders is the people, besides the signed-in accounts, that may send videos to the bots.
type Senders []string

// CleanSenders checks a list somebody typed and drops repeats.
func CleanSenders(in []string) (Senders, error) {
	out := Senders{}
	for _, raw := range in {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		who := raw
		if m := reUsername.FindStringSubmatch(raw); m != nil {
			who = "@" + strings.ToLower(m[1])
		} else if !reUserID.MatchString(raw) {
			return nil, fmt.Errorf("%q is not a Telegram username or a user id", raw)
		}
		if !slices.Contains(out, who) {
			out = append(out, who)
		}
	}
	if len(out) > allowLimit {
		return nil, fmt.Errorf("at most %d people can be listed", allowLimit)
	}
	return out, nil
}

// ParseSenders reads the settings value. An entry that cannot be read allows nobody.
func ParseSenders(raw string) Senders {
	var out Senders
	for _, one := range strings.Split(raw, ",") {
		if who, err := CleanSenders([]string{one}); err == nil {
			out = append(out, who...)
		}
	}
	return out
}

// LoadSenders reads the list from the settings file, so a change counts at once.
func LoadSenders(envPath string) Senders {
	m, err := godotenv.Read(envPath)
	if err != nil {
		return nil
	}
	return ParseSenders(m[AllowKey])
}

// Env is the settings file value.
func (s Senders) Env() string { return strings.Join(s, ",") }

// Allows reports that this person is on the list.
func (s Senders) Allows(userID int64, username string) bool {
	return slices.Contains(s, strconv.FormatInt(userID, 10)) ||
		(username != "" && slices.Contains(s, "@"+strings.ToLower(username)))
}
