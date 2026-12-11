package execution

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// ToolsVersion is the optional wireguard-tools diagnostic, not a kernel version.
func ToolsVersion() string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "wg", "--version").Output()
	if err != nil {
		return ""
	}
	fields := strings.Fields(string(out))
	if len(fields) < 2 || fields[0] != "wireguard-tools" || !strings.HasPrefix(fields[1], "v") {
		return ""
	}
	return fields[1]
}
