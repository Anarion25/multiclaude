package main

import "testing"

func TestClaudeAppURL(t *testing.T) {
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"https://claude.ai/code/project/chan_1?thread=cmsg_2", "claude://code/project/chan_1?thread=cmsg_2", true},
		{"https://claude.ai/chat/abc", "", false},
		{"https://claude.ai/code/", "", false},
		{"https://exemple.fr/code/x", "", false},
	}
	for _, c := range cases {
		got, ok := claudeAppURL(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("claudeAppURL(%q) = %q, %v ; attendu %q, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}
