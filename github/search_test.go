package github

import "testing"

func TestRepoFromURL(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{"https://github.com/owner/repo/pull/123", "owner/repo"},
		{"https://github.com/org/project/issues/456", "org/project"},
		{"https://github.com/a/b", "a/b"},
	}
	for _, tt := range tests {
		got := repoFromURL(tt.url)
		if got != tt.want {
			t.Errorf("repoFromURL(%q) = %q, want %q", tt.url, got, tt.want)
		}
	}
}
