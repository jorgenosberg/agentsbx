package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type fakeHost struct {
	host
	sbxCalls [][]string
	opened   []string
	created  []string
	template []byte
	exists   bool
	checkErr error
	repos    []string
}

func newFakeHost() *fakeHost {
	f := &fakeHost{}
	f.host = host{
		sbx:           func(args ...string) error { f.sbxCalls = append(f.sbxCalls, args); return nil },
		sbxOutput:     func(...string) ([]byte, error) { return []byte(lockedJSON), nil },
		mcpRegistered: func(string) (bool, error) { return false, nil },
		exe:           func() (string, error) { return "/bin/agentsbx", nil },
		gitConfig: func(k string) string {
			return map[string]string{"user.name": "Ada", "user.email": "ada@example.com"}[k]
		},
		open:         func(u string) { f.opened = append(f.opened, u) },
		opItemExists: func(string, string) bool { return f.exists },
		opCreate: func(vault, title string, tpl []byte) error {
			f.created = append(f.created, vault+"/"+title)
			f.template = tpl
			return nil
		},
		checkToken: func(repo, token string) (string, error) { return "ok " + repo, f.checkErr },
		createRepo: func(repo string) error { f.repos = append(f.repos, repo); return nil },
	}
	return f
}

func runWizard(t *testing.T, f *fakeHost, dir, name, input string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := runInit(newPrompter(strings.NewReader(input), &out), f.host, dir, name)
	return out.String(), err
}

func TestInitWritesProfile(t *testing.T) {
	dir := t.TempDir()
	f := newFakeHost()
	// defaults for name and email, vault, no harden, register MCP, no repo
	out, err := runWizard(t, f, dir, "demo", "\n\nVault One\nn\ny\n\n")
	if err != nil {
		t.Fatal(err)
	}
	env, _ := os.ReadFile(filepath.Join(dir, "profiles", "demo.env"))
	if !strings.Contains(string(env), "GIT_AUTHOR_NAME=Ada\n") || !strings.Contains(string(env), "GIT_COMMITTER_EMAIL=ada@example.com\n") {
		t.Errorf("env = %q", env)
	}
	tc, _ := os.ReadFile(filepath.Join(dir, "profiles", "demo.token-cmd"))
	if string(tc) != "op read \"op://Vault One/gh-pat-{repo}/password\"\n" {
		t.Errorf("token-cmd = %q", tc)
	}
	// the written profile must load
	if _, err := loadProfile(dir, filepath.Join(dir, "assets"), "demo"); err != nil {
		t.Error(err)
	}
	want := []string{"mcp", "add", "none", "--command", "/bin/agentsbx", "--args", "mcp-none"}
	if len(f.sbxCalls) != 1 || !slices.Equal(f.sbxCalls[0], want) {
		t.Errorf("sbx calls = %v", f.sbxCalls)
	}
	if !strings.Contains(out, "agentsbx token demo owner/repo") {
		t.Errorf("out = %q", out)
	}
}

func TestInitHardenAndToken(t *testing.T) {
	dir := t.TempDir()
	f := newFakeHost()
	f.mcpRegistered = func(string) (bool, error) { return true, nil }
	_, err := runWizard(t, f, dir, "demo", "\n\nV\ny\n1\nme/repo\nsecret-token\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(f.sbxCalls) != len(hardenSettings) {
		t.Errorf("sbx calls = %d, want %d", len(f.sbxCalls), len(hardenSettings))
	}
	if !slices.Equal(f.created, []string{"V/gh-pat-repo"}) {
		t.Errorf("created = %v", f.created)
	}
	if strings.Contains(string(f.template), "\n") || !strings.Contains(string(f.template), `"value":"secret-token"`) {
		t.Errorf("template = %s", f.template)
	}
	if len(f.opened) != 1 {
		t.Errorf("opened = %v", f.opened)
	}
}

func TestInitKeepsExistingProfile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "profiles", "demo.env"), "X=1\n")
	writeFile(t, filepath.Join(dir, "profiles", "demo.token-cmd"), "echo t\n")
	f := newFakeHost()
	f.mcpRegistered = func(string) (bool, error) { return true, nil }
	if _, err := runWizard(t, f, dir, "demo", "\nn\n\n"); err != nil {
		t.Fatal(err)
	}
	if env, _ := os.ReadFile(filepath.Join(dir, "profiles", "demo.env")); string(env) != "X=1\n" {
		t.Errorf("env overwritten: %q", env)
	}
}

func TestInitRejects(t *testing.T) {
	f := newFakeHost()
	if _, err := runWizard(t, f, t.TempDir(), "Bad Name", ""); err == nil {
		t.Error("bad profile name: want error")
	}
	if _, err := runWizard(t, f, t.TempDir(), "demo", "\n\nbad\"vault\n"); err == nil {
		t.Error("unsafe vault: want error")
	}
}

func TestSetupTokenNonOpCommand(t *testing.T) {
	f := newFakeHost()
	var out bytes.Buffer
	if err := setupToken(newPrompter(strings.NewReader(""), &out), f.host, "echo hi", "me/repo"); err != nil {
		t.Fatal(err)
	}
	if len(f.created) != 0 || strings.Contains(out.String(), "echo hi") || !strings.Contains(out.String(), "store the token") {
		t.Errorf("created=%v out=%q", f.created, out.String())
	}
}

func TestSetupTokenGuards(t *testing.T) {
	cmd := `op read "op://V/gh-pat-{repo}/password"`
	f := newFakeHost()
	f.exists = true
	err := setupToken(newPrompter(strings.NewReader("t\n"), &bytes.Buffer{}), f.host, cmd, "me/repo")
	if err == nil || len(f.created) != 0 {
		t.Errorf("existing item: err=%v created=%v", err, f.created)
	}
	f = newFakeHost()
	f.checkErr = errors.New("too broad")
	err = setupToken(newPrompter(strings.NewReader("t\n"), &bytes.Buffer{}), f.host, cmd, "me/repo")
	if err == nil || len(f.created) != 0 {
		t.Errorf("bad token: err=%v created=%v", err, f.created)
	}
	if err := setupToken(newPrompter(strings.NewReader("\n"), &bytes.Buffer{}), newFakeHost().host, cmd, "bad repo"); err == nil {
		t.Error("bad repo: want error")
	}
}

func TestParseOpRead(t *testing.T) {
	v, i, ok := parseOpRead(`op read "op://My Vault/gh-pat-{repo}/password"`, "me/r")
	if !ok || v != "My Vault" || i != "gh-pat-r" {
		t.Errorf("got %q %q %v", v, i, ok)
	}
	if _, _, ok := parseOpRead(`echo token`, "r"); ok {
		t.Error("non-op command matched")
	}
}

func TestPATURL(t *testing.T) {
	u, err := url.Parse(patURL("me/repo", 90))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	for k, want := range map[string]string{"target_name": "me", "name": "agentsbx-repo", "expires_in": "90", "contents": "write", "pull_requests": "write", "metadata": "read"} {
		if q.Get(k) != want {
			t.Errorf("%s = %q, want %q", k, q.Get(k), want)
		}
	}
	if len(q.Get("name")) > 40 {
		t.Error("name over GitHub's 40 character limit")
	}
}

func TestOpTemplate(t *testing.T) {
	b, err := opTemplate("t", `a"b`)
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Fields []struct{ ID, Value string }
	}
	if err := json.Unmarshal(b, &v); err != nil || v.Fields[0].ID != "password" || v.Fields[0].Value != `a"b` {
		t.Errorf("%s %v", b, err)
	}
}

func TestInitNewRepo(t *testing.T) {
	f := newFakeHost()
	f.mcpRegistered = func(string) (bool, error) { return true, nil }
	// new profile, no harden, create a new repo (confirm), token
	if _, err := runWizard(t, f, t.TempDir(), "demo", "\n\nV\nn\n2\nme/fresh\ny\ntok\n"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(f.repos, []string{"me/fresh"}) || !slices.Equal(f.created, []string{"V/gh-pat-fresh"}) {
		t.Errorf("repos=%v created=%v", f.repos, f.created)
	}
}

func TestInitNewRepoDeclined(t *testing.T) {
	f := newFakeHost()
	f.mcpRegistered = func(string) (bool, error) { return true, nil }
	if _, err := runWizard(t, f, t.TempDir(), "demo", "\n\nV\nn\n2\nme/fresh\nn\n"); err == nil || len(f.repos) != 0 || len(f.created) != 0 {
		t.Errorf("err=%v repos=%v created=%v", err, f.repos, f.created)
	}
	if _, err := runWizard(t, newFakeHost(), t.TempDir(), "demo", "\n\nV\nn\n3\n"); err == nil {
		t.Error("bad choice: want error")
	}
}

func TestOwnerTokenCommand(t *testing.T) {
	for _, owner := range []string{"one", "two"} {
		_, item, ok := parseOpRead(`op read "op://V/gh-pat-{owner}-{repo}/password"`, owner+"/backend")
		if !ok || item != "gh-pat-"+owner+"-backend" {
			t.Fatalf("unexpected item %q for %s", item, owner)
		}
	}
}

func TestCheckRepositories(t *testing.T) {
	for _, list := range []string{"", "[]", `[{"full_name":"other/repo"}]`, `[{"full_name":"me/repo"},{"full_name":"me/second"}]`, `[{"full_name":"ME/repo"}]`} {
		_, err := checkRepositories("me/repo", func(path string, v any) error {
			if path == "/repos/me/repo" {
				return json.Unmarshal([]byte(`{"full_name":"me/repo"}`), v)
			}
			if list == "" {
				return errors.New("unavailable")
			}
			return json.Unmarshal([]byte(list), v)
		})
		if (err == nil) != (list == `[{"full_name":"ME/repo"}]`) {
			t.Errorf("list %q: %v", list, err)
		}
	}
}
