package panel

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/Aryan-mor/kino/internal/config"
	"github.com/Aryan-mor/kino/internal/setup"
)

// AddBotJob is the job kind of adding a bot by its token.
const AddBotJob = "add-bot"

// handleAddBot refuses a bad token at once. The Telegram check runs as a job, so the page can show
// what it is doing.
func (p *panel) handleAddBot(w http.ResponseWriter, r *http.Request, cur fileSettings, token string) {
	id, err := config.BotID(token)
	if err != nil {
		writeError(w, http.StatusBadRequest, "paste a token from @BotFather")
		return
	}
	if hasBot(cur.tokens, id) {
		writeError(w, http.StatusBadRequest, "that bot is already listed")
		return
	}
	work := func(ctx context.Context, step Step) (any, error) {
		return p.addBot(ctx, cur, token, step)
	}
	if p.o.StartJob != nil {
		writeJob(w, nil, p.o.StartJob(AddBotJob, work))
		return
	}
	out, err := work(r.Context(), func(string, string) {})
	if err != nil {
		writePanelError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// addBot checks only the new bot. Connecting the others again would disturb the running ones.
func (p *panel) addBot(ctx context.Context, cur fileSettings, token string, step Step) (any, error) {
	name := ""
	if p.o.Verify != nil {
		step("Connecting the bot to Telegram and looking for the library channel", "wait")
		report, err := p.o.Verify(ctx, cur.apiID, cur.hash, cur.channel, []string{token})
		if err != nil {
			return nil, err
		}
		if slices.ContainsFunc(report.Bots, func(b setup.BotReport) bool { return !b.OK }) {
			return nil, &rejected{report: report}
		}
		if len(report.Bots) > 0 {
			name = report.Bots[0].Name
			step(fmt.Sprintf("%s is an admin of %s", name, report.Channel), "ok")
		}
	}
	step("Saving the token", "wait")
	if err := p.saveBot(token); err != nil {
		return nil, err
	}
	step("Token saved. Restart to connect the bot.", "ok")
	if username := strings.TrimPrefix(name, "@"); p.o.OnBotAdded != nil && username != name {
		p.o.OnBotAdded([]string{username})
	}
	return map[string]any{"ok": true, "restart": true}, nil
}

// saveBot reads the file again, because it may have changed while Telegram was asked.
func (p *panel) saveBot(token string) error {
	cur, err := readFile(p.o.EnvPath)
	if err != nil {
		return err
	}
	id, err := config.BotID(token)
	if err != nil || hasBot(cur.tokens, id) {
		return err
	}
	tokens := append(cur.tokens, token)
	return setup.UpdateEnv(p.o.EnvPath, map[string]string{"TELEGRAM_BOT_TOKENS": strings.Join(tokens, ",")})
}

func hasBot(tokens []string, id int64) bool {
	return slices.ContainsFunc(tokens, func(token string) bool {
		have, _ := config.BotID(token)
		return have == id
	})
}
