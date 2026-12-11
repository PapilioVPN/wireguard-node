package routing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// The kernel handle, not the table name, identifies the object at cleanup.
// A name reused by another process must not be deleted.
type natTable struct {
	nft    string
	name   string
	handle uint64
	rule   uint64
}

type nftRuleRecord struct {
	Family string `json:"family"`
	Table  string `json:"table"`
	Chain  string `json:"chain"`
	Handle uint64 `json:"handle"`
}

type nftTableRecord struct {
	Name    string `json:"name"`
	Family  string `json:"family"`
	Handle  uint64 `json:"handle"`
	Comment string `json:"comment"`
}

func (t *natTable) install(ingress, egress int) error {
	rules := fmt.Sprintf("create table ip %[1]s { comment %[1]q; }\n"+
		"add chain ip %[1]s postrouting { type nat hook postrouting priority srcnat; policy accept; }\n"+
		"add rule ip %[1]s postrouting iif %[2]d oif %[3]d masquerade\n", t.name, ingress, egress)
	// nft 1.0.9 drops a textual batch when JSON echo reads a pipe. Passing
	// the bounded batch as one argument keeps one atomic kernel transaction.
	out, err := t.command("-j", "-a", "-e", rules)
	if err != nil {
		return fmt.Errorf("install WireGuard NAT: %w", err)
	}
	var result struct {
		NFTables []struct {
			Create struct{ Table nftTableRecord }
			Add    struct{ Rule nftRuleRecord }
		}
	}
	if err := json.Unmarshal(out, &result); err != nil {
		return err
	}
	for _, r := range result.NFTables {
		if t.owns(r.Create.Table) {
			t.handle = r.Create.Table.Handle
		}
		if t.contains(r.Add.Rule) {
			t.rule = r.Add.Rule.Handle
		}
	}
	if t.handle == 0 || t.rule == 0 {
		return errors.New("nft did not acknowledge the owned table and rule handles")
	}
	return nil
}

func (t *natTable) contains(rule nftRuleRecord) bool {
	return rule.Family == "ip" && rule.Table == t.name && rule.Chain == "postrouting" && rule.Handle != 0
}

func (t *natTable) owns(table nftTableRecord) bool {
	return table.Name == t.name && table.Family == "ip" && table.Comment == t.name && table.Handle != 0
}

// Read back only this table. It also recovers the handle if a batch was
// committed but the command's acknowledgement was lost.
func (t *natTable) observed() (handle uint64, rulePresent bool, err error) {
	out, err := t.command("-j", "-a", "list", "table", "ip", t.name)
	if errors.Is(err, os.ErrNotExist) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	var result struct {
		NFTables []struct {
			Table nftTableRecord
			Rule  nftRuleRecord
		}
	}
	if err := json.Unmarshal(out, &result); err != nil {
		return 0, false, err
	}
	for _, r := range result.NFTables {
		if t.owns(r.Table) {
			handle = r.Table.Handle
		}
		if t.contains(r.Rule) && r.Rule.Handle == t.rule {
			rulePresent = true
		}
	}
	return handle, rulePresent, nil
}

func (t *natTable) remove() error {
	handle := t.handle
	if handle == 0 {
		h, _, err := t.observed()
		if err != nil || h == 0 {
			return err
		}
		handle = h
	}
	_, err := t.command("delete", "table", "ip", "handle", strconv.FormatUint(handle, 10))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (t *natTable) command(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, t.nft, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		message := strings.TrimSpace(string(exit.Stderr))
		if strings.Contains(message, "No such file or directory") {
			return nil, fmt.Errorf("%w: %s", os.ErrNotExist, message)
		}
		return nil, fmt.Errorf("%w: %s", err, message)
	}
	return out, err
}
