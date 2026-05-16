package githubstore

import "testing"

func TestWithAuthURL(t *testing.T) {
	got := withAuthURL("https://github.com/org/repo.git", "u", "t")
	want := "https://u:t@github.com/org/repo.git"
	if got != want {
		t.Fatalf("unexpected auth url: got=%s want=%s", got, want)
	}
}

func TestConfigValidate(t *testing.T) {
	cfg := Config{}
	if err := cfg.validate(); err == nil {
		t.Fatal("expected missing remote url error")
	}
}
