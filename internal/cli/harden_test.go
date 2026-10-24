package cli

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
)

const lockedJSON = `{"rules":[
 {"id":"default-fs-read-allow-all","scope":"global","resource_type":"filesystem:read","decision":"allow"},
 {"id":"default-deny-all","scope":"global","resource_type":"network","decision":"deny"}]}`

const balancedJSON = `{"rules":[
 {"id":"default-deny-all","scope":"global","resource_type":"network","decision":"deny"},
 {"id":"allow-npm","scope":"global","resource_type":"network","decision":"allow"}]}`

func TestNetworkLockedDown(t *testing.T) {
	for name, tc := range map[string]struct {
		in   string
		want bool
	}{
		"deny only":         {lockedJSON, true},
		"extra allow":       {balancedJSON, false},
		"no network rules":  {`{"rules":[]}`, false},
		"sandbox rule only": {`{"rules":[{"id":"default-deny-all","scope":"global","resource_type":"network","decision":"deny"},{"id":"kit","scope":"sandbox","resource_type":"network","decision":"allow"}]}`, true},
		"allow-all":         {`{"rules":[{"id":"default-allow-all","scope":"global","resource_type":"network","decision":"allow"}]}`, false},
	} {
		got, err := networkLockedDown([]byte(tc.in))
		if err != nil || got != tc.want {
			t.Errorf("%s: got %v, %v", name, got, err)
		}
	}
	if _, err := networkLockedDown([]byte("not json")); err == nil {
		t.Error("bad json: want error")
	}
}

// hardenFake serves policy ls answers in order and records sbx calls.
func hardenFake(ls []string, initErr error) (host, *[]string) {
	var calls []string
	h := host{
		sbx: func(args ...string) error {
			calls = append(calls, strings.Join(args, " "))
			if slices.Equal(args[:2], []string{"policy", "init"}) {
				return initErr
			}
			return nil
		},
		sbxOutput: func(...string) ([]byte, error) {
			out := ls[0]
			if len(ls) > 1 {
				ls = ls[1:]
			}
			return []byte(out), nil
		},
	}
	return h, &calls
}

func TestHardenAlreadyLocked(t *testing.T) {
	h, calls := hardenFake([]string{lockedJSON}, nil)
	if err := runHarden(h, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	for _, c := range *calls {
		if strings.HasPrefix(c, "policy reset") || strings.HasPrefix(c, "policy init") {
			t.Errorf("touched the policy: %v", *calls)
		}
	}
	if len(*calls) != len(hardenSettings) {
		t.Errorf("calls = %v", *calls)
	}
}

func TestHardenResetsOtherPolicies(t *testing.T) {
	h, calls := hardenFake([]string{balancedJSON}, nil)
	if err := runHarden(h, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if (*calls)[0] != "policy reset --force" || (*calls)[1] != "policy init deny-all" {
		t.Errorf("calls = %v", *calls)
	}
}

func TestHardenInitAlreadyDoneByPrompt(t *testing.T) {
	// not locked, init fails because the daemon's prompt already ran, policy is deny-all afterwards
	h, calls := hardenFake([]string{balancedJSON, lockedJSON}, errors.New("already initialized"))
	if err := runHarden(h, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 2+len(hardenSettings) {
		t.Errorf("calls = %v", *calls)
	}
}

func TestHardenRefusesOpenPolicy(t *testing.T) {
	// init fails and the policy is still not deny-all (user picked Balanced at the prompt)
	h, calls := hardenFake([]string{balancedJSON, balancedJSON}, errors.New("already initialized"))
	err := runHarden(h, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "Locked Down") {
		t.Fatalf("err = %v", err)
	}
	if len(*calls) != 2 {
		t.Errorf("went on to apply settings: %v", *calls)
	}
}
