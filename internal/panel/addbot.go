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
func (p *panel) handleAddBot(w http.ResponseWriter, r *http.Request, cur fileSettings, token string, makeAdmin bool) {
	// This uses the rights of a signed-in account, like sharing the library.
	if makeAdmin && !setup.TrustedClient(r) {
		writeError(w, http.StatusForbidden, "Make a bot an admin from this computer or over Tailscale. The panel is plain HTTP.")
		return
	}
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
		return p.addBot(ctx, cur, token, makeAdmin, step)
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
// When it fails only for lack of admin rights, the result names the bot so the page can ask.
func (p *panel) addBot(ctx context.Context, cur fileSettings, token string, makeAdmin bool, step Step) (any, error) {
	name := ""
	if p.o.Verify != nil {
		step("Connecting the bot to Telegram and looking for the library channel", "wait")
		report, err := p.verifyBot(ctx, cur, token)
		if bot, ok := p.promotable(report); ok {
			if !makeAdmin {
				return map[string]any{"needs_admin": bot}, err
			}
			report, err = p.makeAdminAndVerify(ctx, cur, token, bot, step)
		}
		if err != nil {
			return nil, err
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

// verifyBot tries one bot. A bot that cannot be used is a rejected error.
func (p *panel) verifyBot(ctx context.Context, cur fileSettings, token string) (setup.Report, error) {
	report, err := p.o.Verify(ctx, cur.apiID, cur.hash, cur.channel, []string{token})
	if err == nil && slices.ContainsFunc(report.Bots, func(b setup.BotReport) bool { return !b.OK }) {
		err = &rejected{report: report}
	}
	return report, err
}

// promotable names the bot that would work if it were made an admin.
func (p *panel) promotable(report setup.Report) (string, bool) {
	if p.o.MakeBotAdmin == nil || len(report.Bots) == 0 || !report.Bots[0].NeedsAdmin {
		return "", false
	}
	return report.Bots[0].Name, true
}

func (p *panel) makeAdminAndVerify(ctx context.Context, cur fileSettings, token, bot string, step Step) (setup.Report, error) {
	step(fmt.Sprintf("Making %s an admin of the library channel", bot), "wait")
	if err := p.o.MakeBotAdmin(ctx, cur.channel, strings.TrimPrefix(bot, "@")); err != nil {
		return setup.Report{}, err
	}
	step("Checking the bot again", "wait")
	return p.verifyBot(ctx, cur, token)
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
