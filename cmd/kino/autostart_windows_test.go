//go:build windows

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAutostartValuesStayText(t *testing.T) {
	want := `C:\it's ‘odd’ $env:TEMP\kino`
	got, err := powershell(t.Context(), "[Console]::OutputEncoding = [Text.Encoding]::UTF8\n$dir = "+quoted(want)+"\n$dir")
	if err != nil || got != want {
		t.Errorf("PowerShell read %q, %v", got, err)
	}
}

func TestAutostartScriptIsValid(t *testing.T) {
	a := autostart{Exe: `C:\kino\kino.exe`, Args: "serve", Dir: `C:\kino`, User: `PC\sara`, Boot: true}
	got, err := powershell(t.Context(), `$errors = $null
[void][Management.Automation.Language.Parser]::ParseInput(`+quoted(a.script())+`, [ref]$null, [ref]$errors)
$errors.Count`)
	if err != nil || got != "0" {
		t.Errorf("parse errors: %s, %v", got, err)
	}
}

func TestAutostartFailureSaysWhy(t *testing.T) {
	if _, err := powershell(t.Context(), "throw 'no rights'"); err == nil {
		t.Error("a failed script counts as done")
	}
}

func TestAutostartSkipsGoRun(t *testing.T) {
	if !temporary(filepath.Join(os.TempDir(), "go-build1", "kino.exe")) {
		t.Error("a program of go run would be started after it is gone")
	}
	if temporary(`C:\kino\kino.exe`) {
		t.Error("an installed program counts as temporary")
	}
}
