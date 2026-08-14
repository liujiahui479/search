package api

import "testing"

func TestConfigShadowBranch(t *testing.T) {
	if got, want := configShadowBranch("template-42"), "tower-auto-config/template-42"; got != want {
		t.Fatalf("configShadowBranch() = %q, want %q", got, want)
	}
}

func TestShellQuote(t *testing.T) {
	if got, want := shellQuote("feature/user's-config"), `'feature/user'"'"'s-config'`; got != want {
		t.Fatalf("shellQuote() = %q, want %q", got, want)
	}
}

func TestBuildConfigConflictCommands(t *testing.T) {
	commands := buildConfigConflictCommands("feature/example", "abc123")
	if len(commands) != 5 {
		t.Fatalf("commands count = %d", len(commands))
	}
	if got, want := commands[3], "git merge --no-ff 'abc123'"; got != want {
		t.Fatalf("merge command = %q, want %q", got, want)
	}
}
