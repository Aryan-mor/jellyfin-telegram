package setup

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// OnboardingFile is the name of the channel choices saved during first-run setup.
const OnboardingFile = "onboarding_sources.json"

// ChannelPick is one side of the Channels setup step: Direct File or News.
type ChannelPick struct {
	Enabled  bool     `json:"enabled"`
	AutoAdd  bool     `json:"auto_add"`
	Channels []string `json:"channels"`
}

// OnboardingSources is what first-run setup writes for the service to apply.
type OnboardingSources struct {
	Direct ChannelPick `json:"direct"`
	News   ChannelPick `json:"news"`
}

// DiscoverFunc asks the channel index for one page. Setup uses the signed-in account.
type DiscoverFunc func(ctx context.Context, tag string, page int) (any, error)

func (w *Wizard) handleDiscover(rw http.ResponseWriter, r *http.Request) {
	if w.Discover == nil {
		writeError(rw, http.StatusBadRequest, "channel index is off")
		return
	}
	var body struct {
		Tag  string `json:"tag"`
		Page int    `json:"page"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(rw, http.StatusBadRequest, "bad request")
		return
	}
	tag := strings.TrimSpace(body.Tag)
	if tag != "news" && tag != "direct-file" {
		writeError(rw, http.StatusBadRequest, "unknown channel")
		return
	}
	page, err := w.Discover(r.Context(), tag, body.Page)
	if err != nil {
		writeError(rw, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(rw, http.StatusOK, page)
}

func cleanChannels(in []string) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	for _, raw := range in {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		if inviteLink(s) {
			return nil, errors.New("an invite link cannot be used. Join the channel with this account in Telegram, then give its numeric id (send a message from it to @id_bot) or its @username")
		}
		if seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out, nil
}

func inviteLink(s string) bool {
	low := strings.ToLower(s)
	return strings.Contains(low, "t.me/+") || strings.Contains(low, "joinchat") || strings.HasPrefix(strings.TrimSpace(s), "+")
}

func onboardingOf(v Values) (OnboardingSources, error) {
	direct, err := cleanChannels(v.DirectChannels)
	if err != nil {
		return OnboardingSources{}, err
	}
	news, err := cleanChannels(v.NewsChannels)
	if err != nil {
		return OnboardingSources{}, err
	}
	return OnboardingSources{
		Direct: ChannelPick{Enabled: v.DirectEnabled, AutoAdd: v.DirectAutoAdd, Channels: direct},
		News:   ChannelPick{Enabled: v.NewsEnabled, AutoAdd: v.NewsAutoAdd, Channels: news},
	}, nil
}

func (w *Wizard) dataDirFor(picked map[string]string) string {
	if picked != nil {
		if dir := strings.TrimSpace(picked["DATA_DIR"]); dir != "" {
			return dir
		}
	}
	if dir := strings.TrimSpace(w.DataDir); dir != "" {
		return dir
	}
	return filepath.Join(filepath.Dir(w.env), "data")
}

// WriteOnboarding stores the channel choices for the first service start.
func WriteOnboarding(dir string, src OnboardingSources) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(src, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(dir, OnboardingFile)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// ReadOnboarding loads the channel choices left by first-run setup. A missing file is empty.
func ReadOnboarding(dir string) (OnboardingSources, bool, error) {
	raw, err := os.ReadFile(filepath.Join(dir, OnboardingFile))
	if errors.Is(err, os.ErrNotExist) {
		return OnboardingSources{}, false, nil
	}
	if err != nil {
		return OnboardingSources{}, false, err
	}
	var src OnboardingSources
	if err := json.Unmarshal(raw, &src); err != nil {
		return OnboardingSources{}, false, err
	}
	return src, true, nil
}

// RemoveOnboarding deletes the first-run channel choices after they have been applied.
func RemoveOnboarding(dir string) error {
	err := os.Remove(filepath.Join(dir, OnboardingFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
