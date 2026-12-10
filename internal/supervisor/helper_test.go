package supervisor

import (
	"slices"
	"testing"
)

func TestWithoutAgentEnv(t *testing.T) {
	in := []string{"PATH=/bin", "AI_AGENT=claude", "CLAUDECODE=1", "CLAUDE_CODE_MESSAGING_TOKEN=secret", "HOME=/home/me", "NODE_ENV=development"}
	got := withoutAgentEnv(in)
	want := []string{"PATH=/bin", "HOME=/home/me", "NODE_ENV=development"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
