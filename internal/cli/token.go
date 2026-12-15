package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/jorgenosberg/agentsbx/internal/sandbox"
)

// opReadRe matches the token command that init writes for 1Password.
var opReadRe = regexp.MustCompile(`^op read\s+"op://([^/"]+)/([^/"]+)/password"$`)

func expandTokenCommand(cmd, repo string) string {
	owner, name, _ := strings.Cut(repo, "/")
	return strings.NewReplacer("{owner}", owner, "{repo}", name).Replace(cmd)
}

// parseOpRead returns the vault and item title a token command reads for repo.
func parseOpRead(tokenCmd, repo string) (vault, item string, ok bool) {
	m := opReadRe.FindStringSubmatch(strings.TrimSpace(expandTokenCommand(tokenCmd, repo)))
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}

// patURL opens GitHub's new fine-grained token form with owner, name and
// permissions filled in. The repository selection can't be prefilled.
func patURL(repo string, days int) string {
	owner, name, _ := strings.Cut(repo, "/")
	q := url.Values{}
	q.Set("name", "agentsbx-"+name)
	q.Set("description", "agentsbx sandbox for "+repo)
	q.Set("target_name", owner)
	q.Set("expires_in", fmt.Sprint(days))
	q.Set("contents", "write")
	q.Set("pull_requests", "write")
	q.Set("metadata", "read")
	return "https://github.com/settings/personal-access-tokens/new?" + q.Encode()
}

// opTemplate is the JSON item template for a Password item. It goes to op on
// stdin so the token never shows up in argv.
func opTemplate(title, token string) ([]byte, error) {
	return json.Marshal(map[string]any{
		"title":    title,
		"category": "PASSWORD",
		"fields": []map[string]string{{
			"id": "password", "type": "CONCEALED", "purpose": "PASSWORD", "label": "password", "value": token,
		}},
	})
}

// host is everything the setup flows do outside this process, so tests can
// replace it.
type host struct {
	sbx           func(args ...string) error
	sbxOutput     func(args ...string) ([]byte, error)
	mcpRegistered func(server string) (bool, error)
	exe           func() (string, error)
	gitConfig     func(key string) string
	open          func(url string)
	opItemExists  func(vault, item string) bool
	opCreate      func(vault, title string, template []byte) error
	checkToken    func(repo, token string) (string, error)
	createRepo    func(repo string) error
}

func defaultHost() host {
	return host{
		sbx: sbx,
		sbxOutput: func(args ...string) ([]byte, error) {
			out, err := exec.Command("sbx", args...).Output()
			if err != nil {
				return nil, fmt.Errorf("sbx %s: %w", args[0], err)
			}
			return out, nil
		},
		mcpRegistered: mcpRegistered,
		exe:           executable,
		gitConfig: func(key string) string {
			out, _ := exec.Command("git", "config", "--get", key).Output()
			return strings.TrimSpace(string(out))
		},
		open: func(u string) {
			bin := "xdg-open"
			if runtime.GOOS == "darwin" {
				bin = "open"
			}
			_ = exec.Command(bin, u).Run()
		},
		opItemExists: func(vault, item string) bool {
			return exec.Command("op", "item", "get", item, "--vault", vault).Run() == nil
		},
		opCreate: func(vault, title string, template []byte) error {
			cmd := exec.Command("op", "item", "create", "--vault", vault, "--title", title, "-")
			cmd.Stdin = strings.NewReader(string(template))
			if out, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("op item create: %w: %s", err, strings.TrimSpace(string(out)))
			}
			return nil
		},
		checkToken: checkToken,
		createRepo: func(repo string) error {
			if out, err := exec.Command("gh", "repo", "create", repo, "--private", "--add-readme").CombinedOutput(); err != nil {
				return fmt.Errorf("gh repo create: %w: %s", err, strings.TrimSpace(string(out)))
			}
			return nil
		},
	}
}

// checkToken confirms the token reaches repo and checks the authenticated repository list.
func checkToken(repo, token string) (string, error) {
	get := func(path string, v any) error {
		req, err := http.NewRequest(http.MethodGet, "https://api.github.com"+path, nil)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/vnd.github+json")
		resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("GET %s: %s", path, resp.Status)
		}
		return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(v)
	}
	return checkRepositories(repo, get)
}

func checkRepositories(repo string, get func(string, any) error) (string, error) {
	var r struct {
		FullName string `json:"full_name"`
	}
	if err := get("/repos/"+repo, &r); err != nil {
		return "", fmt.Errorf("token can't read %s: %w", repo, err)
	}
	var repos []struct {
		FullName string `json:"full_name"`
	}
	if err := get("/user/repos?per_page=100", &repos); err != nil {
		return "", fmt.Errorf("cannot check repository access: %w", err)
	}
	if len(repos) > 1 {
		return "", fmt.Errorf("token reaches %d repositories, not just %s; recreate it with \"Only select repositories\"", len(repos), repo)
	}
	if len(repos) != 1 || !strings.EqualFold(repos[0].FullName, repo) || !strings.EqualFold(r.FullName, repo) {
		return "", fmt.Errorf("expected GitHub to list only %s for this token", repo)
	}
	return "GitHub listed only " + r.FullName, nil
}

// setupToken walks through creating a fine-grained PAT for repo and storing
// it where the profile's token command will read it.
func setupToken(p *prompter, h host, tokenCmd, repo string) error {
	spec := sandbox.Spec{Profile: "x", Agent: "claude", Repo: repo}
	if err := spec.Validate(); err != nil {
		return err
	}
	vault, item, ok := parseOpRead(tokenCmd, repo)
	link := patURL(repo, 90)
	fmt.Fprintf(p.out, "\nCreate a token for %s:\n  %s\n", repo, link)
	fmt.Fprintln(p.out, "Under Repository access, choose \"Only select repositories\" and pick just this repo, then Generate token.")
	h.open(link)
	if !ok {
		fmt.Fprintf(p.out, "The token command isn't an `op read` line, so store the token where your profile command reads it.\n")
		return nil
	}
	if h.opItemExists(vault, item) {
		return fmt.Errorf("1Password item %q already exists in vault %q; delete or rename it first", item, vault)
	}
	token, err := p.secret("Paste the token")
	if err != nil {
		return err
	}
	if token == "" {
		return errors.New("no token entered")
	}
	msg, err := h.checkToken(repo, token)
	if err != nil {
		return err
	}
	fmt.Fprintln(p.out, msg)
	tpl, err := opTemplate(item, token)
	if err != nil {
		return err
	}
	if err := h.opCreate(vault, item, tpl); err != nil {
		return err
	}
	fmt.Fprintf(p.out, "Saved as %q in vault %q.\n", item, vault)
	return nil
}

func newTokenCmd() *cobra.Command {
	var newRepo bool
	cmd := &cobra.Command{
		Use:   "token PROFILE OWNER/REPO",
		Short: "Create a fine-grained GitHub token for one repo and store it in 1Password",
		Long: "Opens GitHub's new token form with the name, owner, expiry and permissions filled in, " +
			"checks the pasted token reaches only that repo, and saves it with `op` where the profile's " +
			"token command reads it. GitHub has no API for creating tokens, so you click Generate yourself. " +
			"With --new the repo is created first, as a private repo with a README.",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := Dir()
			if err != nil {
				return err
			}
			prof, err := loadProfile(dir, "", args[0])
			if err != nil {
				return err
			}
			p, h := newPrompter(cmd.InOrStdin(), cmd.OutOrStdout()), defaultHost()
			if newRepo {
				if err := createRepo(p, h, args[1]); err != nil {
					return err
				}
			}
			return setupToken(p, h, prof.TokenCmd, args[1])
		},
	}
	cmd.Flags().BoolVar(&newRepo, "new", false, "create the repo on GitHub first")
	return cmd
}
