//go:build windows

package main

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

const autostartTimeout = time.Minute

//go:embed autostart.ps1
var autostartScript string

// autostart is the task that starts this program with Windows.
type autostart struct {
	Exe, Args, Dir, User string
	// Boot starts it before anybody signs in. Only an administrator may set that.
	Boot bool
}

func newAutostart(envPath string) (autostart, error) {
	exe, err := os.Executable()
	if err != nil {
		return autostart{}, err
	}
	dir, err := os.Getwd()
	if err != nil {
		return autostart{}, err
	}
	me, err := user.Current()
	if err != nil {
		return autostart{}, err
	}
	args := "serve"
	if envPath != defaultEnv {
		if envPath, err = filepath.Abs(envPath); err != nil {
			return autostart{}, err
		}
		args = "-env " + syscall.EscapeArg(envPath) + " serve"
	}
	return autostart{Exe: exe, Args: args, Dir: dir, User: me.Username}, nil
}

// ensureAutostart makes the task when there is none, so a server that was started once by hand
// also comes back. An existing task stays as it is.
func ensureAutostart(ctx context.Context, envPath string, log *slog.Logger) {
	a, err := newAutostart(envPath)
	if err != nil || temporary(a.Exe) {
		return
	}
	result, err := a.register(ctx)
	if err != nil {
		log.Warn("kino does not start with Windows by itself", "err", err)
		return
	}
	if result == "made" {
		log.Info("kino starts by itself when you sign in to Windows")
	}
}

// temporary is a program built by "go run", which is gone afterwards.
func temporary(exe string) bool {
	rel, err := filepath.Rel(os.TempDir(), exe)
	return err == nil && !strings.HasPrefix(rel, "..")
}

// runAutostart is the command that starts kino with the computer. Without the rights it asks
// Windows for them and runs itself again, with the folder and the user of the first copy.
func runAutostart(ctx context.Context, envPath string, args []string) error {
	a, err := newAutostart(envPath)
	if err != nil {
		return err
	}
	if len(args) == 2 {
		a.Dir, a.User = args[0], args[1]
	}
	if !windows.GetCurrentProcessToken().IsElevated() {
		if len(args) > 0 {
			return errors.New("administrator rights were not given")
		}
		return a.elevate(ctx, envPath)
	}
	a.Boot = true
	_, err = a.register(ctx)
	return err
}

func (a autostart) elevate(ctx context.Context, envPath string) error {
	args := []string{"autostart", a.Dir, a.User}
	if envPath != defaultEnv {
		full, err := filepath.Abs(envPath)
		if err != nil {
			return err
		}
		args = append([]string{"-env", full}, args...)
	}
	for i := range args {
		args[i] = syscall.EscapeArg(args[i])
	}
	fmt.Println("Windows asks for permission now. Choose Yes.")
	_, err := powershell(ctx, fmt.Sprintf(
		"$ErrorActionPreference = 'Stop'\n$p = Start-Process -FilePath %s -ArgumentList %s -Verb RunAs -WindowStyle Hidden -Wait -PassThru\nexit $p.ExitCode",
		quoted(a.Exe), quoted(strings.Join(args, " "))))
	if err != nil {
		return fmt.Errorf("kino was not set to start with the computer: %w", err)
	}
	fmt.Println("Kino starts with the computer now, also before anybody signs in.")
	return nil
}

func (a autostart) register(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, autostartTimeout)
	defer cancel()
	return powershell(ctx, a.script())
}

func (a autostart) script() string {
	boot := "$false"
	if a.Boot {
		boot = "$true"
	}
	return fmt.Sprintf("$exe = %s\n$arguments = %s\n$dir = %s\n$user = %s\n$boot = %s\n%s",
		quoted(a.Exe), quoted(a.Args), quoted(a.Dir), quoted(a.User), boot, autostartScript)
}

// quoted makes a PowerShell text in which nothing is expanded. PowerShell ends such a text at a
// curly quote too.
func quoted(text string) string {
	return "'" + strings.NewReplacer("'", "''", "‘", "‘‘", "’", "’’", "‚", "‚‚", "‛", "‛‛").Replace(text) + "'"
}

func powershell(ctx context.Context, script string) (string, error) {
	script = "$ProgressPreference = 'SilentlyContinue'\n" + script
	var raw []byte
	for _, unit := range utf16.Encode([]rune(script)) {
		raw = binary.LittleEndian.AppendUint16(raw, unit)
	}
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass",
		"-OutputFormat", "Text", "-EncodedCommand", base64.StdEncoding.EncodeToString(raw))
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
	var complaint strings.Builder
	cmd.Stderr = &complaint
	out, err := cmd.Output()
	if err != nil {
		first, _, _ := strings.Cut(strings.TrimSpace(complaint.String()), "\n")
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(first))
	}
	return strings.TrimSpace(string(out)), nil
}
