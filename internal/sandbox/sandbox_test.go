package sandbox

import "testing"

func TestSlugify(t *testing.T) {
	for in, want := range map[string]string{
		"some-repo":       "some-repo",
		"My_Repo.js":      "my-repo-js",
		"feat/new-parser": "feat-new-parser",
		"--a__b--":        "a-b",
		"æøå":             "",
	} {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestName(t *testing.T) {
	tests := []struct {
		spec Spec
		want string
	}{
		{Spec{Profile: "example-corp", Agent: "claude", Repo: "example-corp/Some.Repo"}, "example-corp-claude-some-repo"},
		{Spec{Profile: "personal", Agent: "codex", Repo: "o/r", Branch: "feat/x"}, "personal-codex-r-feat-x"},
		{Spec{Profile: "personal", Agent: "codex", Repo: "o/r", Branch: "feat/x", Workspace: "Two"}, "personal-codex-r-two"},
	}
	for _, tt := range tests {
		got, err := tt.spec.Name()
		if err != nil || got != tt.want {
			t.Errorf("%+v: got %q, %v; want %q", tt.spec, got, err, tt.want)
		}
	}
}

func TestNameInvalid(t *testing.T) {
	for _, s := range []Spec{
		{Profile: "Bad Name", Agent: "claude", Repo: "o/r"},
		{Profile: "example-corp", Agent: "gemini", Repo: "o/r"},
		{Profile: "example-corp", Agent: "claude", Repo: "just-a-name"},
		{Profile: "example-corp", Agent: "claude", Repo: "o/.."},
		{Profile: "example-corp", Agent: "claude", Repo: "../r"},
		{Profile: "example-corp", Agent: "claude", Repo: "o/r", Branch: "-x"},
		{Profile: "example-corp", Agent: "claude", Repo: "o/r", Workspace: "///"},
	} {
		if _, err := s.Name(); err == nil {
			t.Errorf("%+v: want error", s)
		}
	}
}

func TestParseName(t *testing.T) {
	profiles := []string{"example-corp", "personal"}
	r, ok := ParseName("example-corp-claude-some-repo", profiles)
	if !ok || r.Profile != "example-corp" || r.Agent != "claude" || r.Repo != "some-repo" {
		t.Errorf("got %+v, %v", r, ok)
	}
	for _, name := range []string{"claude-myproject", "example-corp-claude-", "work-codex-x"} {
		if r, ok := ParseName(name, profiles); ok {
			t.Errorf("%s: got %+v", name, r)
		}
	}
}
