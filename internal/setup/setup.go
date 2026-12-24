// Package setup is the API behind the first-run screens of the desktop app. They ask only for what
// cannot be worked out: the Telegram details and a language. Everything else happens by itself.
package setup

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Aryan-mor/kino/internal/access"
	"github.com/Aryan-mor/kino/internal/config"
	"github.com/Aryan-mor/kino/internal/indexqual"
	"github.com/Aryan-mor/kino/internal/lang"
)

// Values is what the form submits.
type Values struct {
	APIID       string `json:"api_id"`
	APIHash     string `json:"api_hash"`
	Channel     string `json:"channel"`
	Bots        string `json:"bots"`
	Language    string `json:"language"`
	UILanguage  string `json:"ui_language"`
	JellyfinURL string `json:"jellyfin_url"`
	JellyfinKey string `json:"jellyfin_key"`
	// Seerr is the optional request app.
	Seerr bool `json:"seerr"`
	// Group turns on the shared library: new files are posted again with a signed caption.
	Group bool `json:"group"`
	// TelegramSearch looks up a requested title on Telegram and copies a file it finds.
	TelegramSearch bool `json:"telegram_search"`
	// Mirror asks the first start to set up a public channel for films and series.
	// MirrorChannel, when set, is a channel the user already has. Otherwise a new one is created.
	// The title and username are optional; empty ones are chosen at random.
	Mirror         bool   `json:"mirror"`
	MirrorTitle    string `json:"mirror_title"`
	MirrorUsername string `json:"mirror_username"`
	MirrorChannel  string `json:"mirror_channel"`
	// Auto means the Telegram details come from the automatic setup held on the server: the
	// api_id, the channel and the bot tokens never pass through the browser.
	Auto bool `json:"auto"`
	// Folder is the one folder the program keeps everything in: Jellyfin, Seerr, the cache and the
	// library. Empty keeps the current place.
	Folder string `json:"folder"`
	// Direct File and News channels chosen during first-run setup.
	DirectEnabled  bool     `json:"direct_enabled"`
	DirectAutoAdd  bool     `json:"direct_auto_add"`
	DirectChannels []string `json:"direct_channels"`
	NewsEnabled    bool     `json:"news_enabled"`
	NewsAutoAdd    bool     `json:"news_auto_add"`
	NewsChannels   []string `json:"news_channels"`
	// IndexQualities is the picture sizes to keep. Empty means every size.
	IndexQualities []string `json:"index_qualities"`
	IndexSkipCam   bool     `json:"index_skip_cam"`
}

// BotReport is the result of trying one bot.
type BotReport struct {
	Name  string `json:"name"`
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
	// NeedsAdmin is a bot with a good token that only lacks the admin rights in the channel.
	NeedsAdmin bool `json:"needs_admin,omitempty"`
}

// Report is the result of trying the submitted values.
type Report struct {
	Channel string      `json:"channel"`
	Videos  int         `json:"videos"`
	Bots    []BotReport `json:"bots"`
}

// Verifier tries the values against Telegram.
type Verifier func(ctx context.Context, apiID int, apiHash string, channel int64, tokens []string) (Report, error)

// Status is shown while the service prepares itself, and at the end.
type Status struct {
	Stage   string `json:"stage"`
	Percent int    `json:"percent"`
	// Detail says what the stage is doing right now: bytes done, a speed, or a hint that a wait is
	// normal. The page shows it under the bar, so a quiet stage does not look frozen.
	Detail   string   `json:"detail,omitempty"`
	Ready    bool     `json:"ready"`
	Error    string   `json:"error,omitempty"`
	URLs     []string `json:"urls,omitempty"`
	User     string   `json:"user,omitempty"`
	Password string   `json:"password,omitempty"`
	// Seerr is true when requests are served under /seerr/.
	Seerr bool `json:"seerr,omitempty"`
}

// statusResponse is what the page polls: the status and the log so far.
type statusResponse struct {
	Status
	// Waiting is true until the form is saved, so the app knows to show the form again.
	Waiting bool     `json:"waiting"`
	Log     []string `json:"log"`
}

// Wizard serves the setup. Every request must carry the code. The form takes Telegram secrets, and
// the port may be reachable by others on the network.
type Wizard struct {
	code   string
	env    string
	verify Verifier

	mu     sync.Mutex
	status Status
	saved  chan struct{}
	once   sync.Once

	auto   Auto
	st     autoState
	notify func(Status)

	log []string

	// AutoFilter serves the auto-add filter under /setup. Set it before Handler or Waiting.
	AutoFilter Mounter

	// DefaultFolder is where files go when the person does not choose. Set it before Handler.
	DefaultFolder string

	// First says that this start has no settings yet. Set it before Waiting.
	First bool

	// DataDir is where first-run setup writes onboarding_sources.json. Set it before Handler.
	DataDir string

	// Discover asks the channel index. Set it before Handler. Nil turns the setup search off.
	Discover DiscoverFunc
}

// Mounter adds endpoints to a page, behind that page's code check.
type Mounter interface {
	Mount(mux *http.ServeMux, prefix string, guard func(http.HandlerFunc) http.HandlerFunc)
}

// New returns a Wizard that writes to the settings file at envPath.
func New(envPath string, verify Verifier) (*Wizard, error) {
	code, err := access.Code(envPath)
	if err != nil {
		return nil, err
	}
	return &Wizard{code: code, env: envPath, verify: verify, saved: make(chan struct{})}, nil
}

// Session answers the desktop app on this computer, in every phase of a start.
func (w *Wizard) Session() http.HandlerFunc {
	return access.Session(w.code, func() bool {
		w.mu.Lock()
		defer w.mu.Unlock()
		return w.First && !w.status.Ready
	})
}

// Code returns the secret that opens the page.
func (w *Wizard) Code() string { return w.code }

// Saved is closed once the user has saved working values.
func (w *Wizard) Saved() <-chan struct{} { return w.saved }

func (w *Wizard) isSaved() bool {
	select {
	case <-w.saved:
		return true
	default:
		return false
	}
}

// Notify calls fn for every later status, and once with the status already stored.
func (w *Wizard) Notify(fn func(Status)) {
	w.mu.Lock()
	w.notify = fn
	s := w.status
	w.mu.Unlock()
	if fn != nil {
		fn(s)
	}
}

// maxLog is how many lines of the install log the page can ask for.
const maxLog = 300

// Logf adds a line to the log the page shows while it installs. It is kept in memory only.
func (w *Wizard) Logf(format string, args ...any) {
	line := time.Now().Format("15:04:05") + "  " + fmt.Sprintf(format, args...)
	w.mu.Lock()
	defer w.mu.Unlock()
	w.addLogLocked(line)
}

// LogLines returns the log so far, oldest first.
func (w *Wizard) LogLines() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]string(nil), w.log...)
}

func (w *Wizard) addLogLocked(line string) {
	w.log = append(w.log, line)
	if len(w.log) > maxLog {
		w.log = append([]string(nil), w.log[len(w.log)-maxLog:]...)
	}
}

// SetStatus updates what the page shows. A new stage, and a failure, also go into the log.
func (w *Wizard) SetStatus(s Status) {
	w.mu.Lock()
	if s.Stage != "" && s.Stage != w.status.Stage {
		w.addLogLocked(time.Now().Format("15:04:05") + "  " + s.Stage)
	}
	if s.Error != "" && s.Error != w.status.Error {
		w.addLogLocked(time.Now().Format("15:04:05") + "  Error: " + s.Error)
	}
	w.status = s
	fn := w.notify
	w.mu.Unlock()
	if fn != nil {
		fn(s)
	}
}

// Handler serves the page and its API.
func (w *Wizard) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /setup", access.Page)
	w.autoRoutes(mux)
	mux.HandleFunc("POST /setup/folder", w.guard(w.handleFolder))
	mux.HandleFunc("GET /setup/folder", w.guard(w.handleFolderDefault))
	mux.HandleFunc("POST /setup/verify", w.guard(w.handleVerify))
	mux.HandleFunc("POST /setup/save", w.guard(w.handleSave))
	mux.HandleFunc("POST /setup/sources/discover", w.guard(w.trusted(w.handleDiscover)))
	mux.HandleFunc("GET /setup/status", w.guard(func(rw http.ResponseWriter, _ *http.Request) {
		w.mu.Lock()
		out := statusResponse{Status: w.status, Waiting: w.First && !w.isSaved(), Log: append([]string(nil), w.log...)}
		w.mu.Unlock()
		writeJSON(rw, http.StatusOK, out)
	}))
	if w.AutoFilter != nil {
		w.AutoFilter.Mount(mux, "/setup", w.guard)
	}
	return mux
}

// Waiting serves the setup paths and tells anyone else to come back, while nothing else is up yet.
// The panel is the exception. A restart leaves the desktop app open, and a failed poll there means
// "Something went wrong". The quiet answers set starting, so the app waits instead of treating the
// empty reply as a server with no accounts.
func (w *Wizard) Waiting() http.Handler {
	setup, session := w.Handler(), w.Session()
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == access.SessionPath {
			session(rw, r)
			return
		}
		if r.URL.Path == "/setup" || strings.HasPrefix(r.URL.Path, "/setup/") {
			setup.ServeHTTP(rw, r)
			return
		}

		if r.Method == http.MethodGet && (r.URL.Path == "/panel" || strings.HasPrefix(r.URL.Path, "/panel/")) {
			serveWaitingPanel(rw, r)
			return
		}
		writeJSON(rw, http.StatusServiceUnavailable, map[string]string{
			"error": "The program is still starting. Wait a moment.",
		})
	})
}

func serveWaitingPanel(rw http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/panel":
		access.Page(rw, r)
	case "/panel/state":
		writeJSON(rw, http.StatusOK, map[string]any{
			"starting":   true,
			"channel_id": 0, "language": "", "bots": []any{}, "addresses": []any{}, "accounts": []any{},
			"seerr": false, "telegram_search": false, "local": false, "sources": false, "senders": []string{},
		})
	case "/panel/jobs":
		writeJSON(rw, http.StatusOK, map[string]any{"running": false, "progress": []any{}})
	case "/panel/update":
		writeJSON(rw, http.StatusOK, map[string]any{"available": false})
	default:
		writeJSON(rw, http.StatusOK, map[string]any{})
	}
}

func (w *Wizard) guard(next http.HandlerFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if subtle.ConstantTimeCompare([]byte(code), []byte(w.code)) != 1 {
			http.Error(rw, "The code is not right. Open the desktop app on the computer where the service runs.", http.StatusForbidden)
			return
		}
		next(rw, r)
	}
}

// parse checks the values and returns what they mean, or a message the user can act on.
func parse(v Values) (apiID int, channel int64, tokens []string, language string, err error) {
	if _, err := fmt.Sscan(strings.TrimSpace(v.APIID), &apiID); err != nil || apiID <= 0 {
		return 0, 0, nil, "", errors.New("api_id must be the number from my.telegram.org")
	}
	if strings.TrimSpace(v.APIHash) == "" {
		return 0, 0, nil, "", errors.New("api_hash is required")
	}
	if channel, err = config.ParseChannelID(v.Channel); err != nil {
		return 0, 0, nil, "", errors.New("the channel must be a link to one of its messages, or its id")
	}
	if tokens, err = config.ParseTokens(splitTokens(v.Bots)); err != nil {
		return 0, 0, nil, "", errors.New("bots must hold at least one token from @BotFather")
	}
	if language, err = parseExtras(v); err != nil {
		return 0, 0, nil, "", err
	}
	return apiID, channel, tokens, language, nil
}

// parseExtras checks the part both ways share: the language and an existing Jellyfin.
func parseExtras(v Values) (language string, err error) {
	if raw := strings.TrimSpace(v.Language); raw != "" {
		codes, err := lang.List(raw)
		if err != nil || len(codes) == 0 {
			return "", errors.New("pick a subtitle language from the list")
		}
		language = strings.Join(codes, ",")
	}
	if (strings.TrimSpace(v.JellyfinURL) == "") != (strings.TrimSpace(v.JellyfinKey) == "") {
		return "", errors.New("an existing Jellyfin needs both its address and an API key")
	}
	return language, nil
}

// details is what a request settles: the Telegram app, channel and bots, and the language.
type details struct {
	apiID    int
	apiHash  string
	channel  int64
	tokens   []string
	language string
}

// resolve returns the details of a request: typed in the form, or held by the automatic setup.
func (w *Wizard) resolve(v Values) (details, error) {
	if !v.Auto {
		apiID, channel, tokens, language, err := parse(v)
		return details{apiID, strings.TrimSpace(v.APIHash), channel, tokens, language}, err
	}
	w.mu.Lock()
	st := w.st
	w.mu.Unlock()
	if st.apiID == 0 || st.found == nil || len(st.found.Tokens) == 0 {
		return details{}, errors.New("the automatic setup has not finished yet")
	}
	language, err := parseExtras(v)
	if err != nil {
		return details{}, err
	}
	return details{st.apiID, st.apiHash, st.found.ChannelID, append([]string(nil), st.found.Tokens...), language}, nil
}

func (w *Wizard) handleVerify(rw http.ResponseWriter, r *http.Request) {
	var v Values
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		writeError(rw, http.StatusBadRequest, "bad request")
		return
	}
	d, err := w.resolve(v)
	if err != nil {
		writeError(rw, http.StatusBadRequest, err.Error())
		return
	}
	report, err := w.verify(r.Context(), d.apiID, d.apiHash, d.channel, d.tokens)
	if err != nil {
		writeError(rw, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(rw, http.StatusOK, report)
}

func (w *Wizard) handleSave(rw http.ResponseWriter, r *http.Request) {
	var v Values
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		writeError(rw, http.StatusBadRequest, "bad request")
		return
	}
	d, err := w.resolve(v)
	if err != nil {
		writeError(rw, http.StatusBadRequest, err.Error())
		return
	}
	env := map[string]string{
		"TELEGRAM_API_ID":        fmt.Sprint(d.apiID),
		"TELEGRAM_API_HASH":      d.apiHash,
		"TELEGRAM_CHANNEL_ID":    fmt.Sprint(d.channel),
		"TELEGRAM_BOT_TOKENS":    strings.Join(d.tokens, ","),
		"SUBTITLE_LANGUAGE":      d.language,
		"JELLYFIN_URL":           strings.TrimRight(strings.TrimSpace(v.JellyfinURL), "/"),
		"JELLYFIN_API_KEY":       strings.TrimSpace(v.JellyfinKey),
		"SEERR_MANAGED":          fmt.Sprint(v.Seerr),
		"SIGNED_LIBRARY":         fmt.Sprint(v.Group),
		"TELEGRAM_SEARCH":        fmt.Sprint(v.TelegramSearch),
		"INBOX_DELETE_ORIGINALS": "false",
		"MIRROR_SETUP":           fmt.Sprint(v.Mirror),
		"MIRROR_TITLE":           strings.TrimSpace(v.MirrorTitle),
		"MIRROR_USERNAME":        strings.TrimPrefix(strings.TrimSpace(v.MirrorUsername), "@"),
		"MIRROR_CHANNEL":         strings.TrimSpace(v.MirrorChannel),
	}
	if code, ok := config.NormalizeUILanguage(v.UILanguage); ok {
		env["UI_LANGUAGE"] = code
	}
	pickedQual, err := indexqual.Clean(v.IndexQualities)
	if err != nil {
		writeError(rw, http.StatusBadRequest, err.Error())
		return
	}
	env[indexqual.Key] = pickedQual.Env()
	env[indexqual.SkipCAMKey] = strconv.FormatBool(v.IndexSkipCam)
	onboard, err := onboardingOf(v)
	if err != nil {
		writeError(rw, http.StatusBadRequest, err.Error())
		return
	}
	var picked map[string]string
	if folder := strings.TrimSpace(v.Folder); folder != "" {
		picked, err = w.useFolder(folder)
		if err != nil {
			writeError(rw, http.StatusBadRequest, err.Error())
			return
		}
		for k, val := range picked {
			env[k] = val
		}
	}
	if err = UpdateEnv(w.env, env); err != nil {
		writeError(rw, http.StatusInternalServerError, "cannot write the settings file: "+err.Error())
		return
	}
	if err = WriteOnboarding(w.dataDirFor(picked), onboard); err != nil {
		writeError(rw, http.StatusInternalServerError, "cannot write the channel choices: "+err.Error())
		return
	}
	w.once.Do(func() { close(w.saved) })
	writeJSON(rw, http.StatusOK, map[string]bool{"ok": true})
}

// useFolder makes the folder the person picked and returns the settings that point at it. Choosing
// the place that is already in use changes nothing.
func (w *Wizard) useFolder(raw string) (map[string]string, error) {
	f, err := PrepareFolder(raw)
	if err != nil {
		return nil, err
	}
	if w.DefaultFolder != "" {
		if def, err := absFolder(w.DefaultFolder); err == nil && sameFolder(def, f.Path) {
			return nil, nil
		}
	}
	layout := LayoutIn(f.Path)
	for _, dir := range []string{layout.Data, layout.Library} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
	}
	return layout.Env(), nil
}

func sameFolder(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// handleFolderDefault tells the page where files go when it is left alone.
func (w *Wizard) handleFolderDefault(rw http.ResponseWriter, _ *http.Request) {
	out := map[string]any{"default": w.DefaultFolder}
	if f, err := CheckFolder(w.DefaultFolder); err == nil {
		out["free"], out["low"] = f.Free, f.Low
	}
	writeJSON(rw, http.StatusOK, out)
}

// handleFolder checks a typed folder without creating it.
func (w *Wizard) handleFolder(rw http.ResponseWriter, r *http.Request) {
	var body struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(rw, http.StatusBadRequest, "bad request")
		return
	}
	f, err := CheckFolder(body.Path)
	if err != nil {
		writeError(rw, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(rw, http.StatusOK, f)
}

// TrustedClient reports that a request comes from this machine or a Tailscale address. Signing in a
// Telegram account is only allowed from there.
func TrustedClient(r *http.Request) bool {
	// A tunnel running on this machine connects from loopback but speaks for someone else, and says
	// so in these headers. A person at this computer sends none of them.
	for _, h := range []string{"X-Forwarded-For", "Forwarded", "X-Real-Ip"} {
		if r.Header.Get(h) != "" {
			return false
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	if ip.IsLoopback() {
		return true
	}
	v4 := ip.To4()
	return v4 != nil && v4[0] == 100 && v4[1]&0xC0 == 64
}

// UpdateEnv sets keys in a settings file. Other lines and their order stay as they are.
func UpdateEnv(path string, values map[string]string) error {
	for k, v := range values {
		if strings.ContainsAny(v, "\r\n") {
			return fmt.Errorf("%s holds a line break", k)
		}
	}
	raw, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	newline := "\n"
	if strings.Contains(string(raw), "\r\n") {
		newline = "\r\n"
	}
	var lines []string
	if len(raw) > 0 {
		lines = strings.Split(strings.TrimRight(string(raw), "\r\n"), newline)
	}
	done := map[string]bool{}
	for i, line := range lines {
		key, _, ok := strings.Cut(line, "=")
		if !ok || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		if v, known := values[strings.TrimSpace(key)]; known {
			lines[i] = strings.TrimSpace(key) + "=" + v
			done[strings.TrimSpace(key)] = true
		}
	}
	for _, key := range sortedKeys(values) {
		if !done[key] {
			lines = append(lines, key+"="+values[key])
		}
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(strings.Join(lines, newline)+newline), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}

func writeJSON(rw http.ResponseWriter, code int, v any) {
	rw.Header().Set("Content-Type", "application/json")
	rw.Header().Set("Cache-Control", "no-store")
	rw.WriteHeader(code)
	_ = json.NewEncoder(rw).Encode(v)
}

func writeError(rw http.ResponseWriter, code int, message string) {
	writeJSON(rw, code, map[string]string{"error": message})
}
