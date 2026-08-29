//go:build windows

package firewall

import (
	"fmt"
	"os/exec"
)

const ruleName = "tg-mtproxy"

// Telegram IP ranges needed for outbound proxy→DC connections.
var telegramIPs = []string{
	"149.154.160.0/19",
	"91.108.56.0/22",
}

// EnsureAllowed opens the given TCP port inbound and allows outbound to Telegram DCs.
func EnsureAllowed(port int) error {
	exec.Command("netsh", "advfirewall", "firewall", "delete", "rule",
		"name="+ruleName, "protocol=TCP", "dir=in").Run()

	out, err := exec.Command("netsh", "advfirewall", "firewall", "add", "rule",
		"name="+ruleName,
		"protocol=TCP",
		"dir=in",
		fmt.Sprintf("localport=%d", port),
		"action=allow",
		"profile=any",
	).CombinedOutput()
	if err != nil {
		return fmt.Errorf("firewall inbound: %s", out)
	}

	// Outbound rules: allow proxy → Telegram DCs (some Windows Server configs block outbound).
	exec.Command("netsh", "advfirewall", "firewall", "delete", "rule",
		"name="+ruleName+"-out", "protocol=TCP", "dir=out").Run()

	for _, ip := range telegramIPs {
		exec.Command("netsh", "advfirewall", "firewall", "add", "rule",
			"name="+ruleName+"-out",
			"protocol=TCP",
			"dir=out",
			"remoteip="+ip,
			"action=allow",
			"profile=any",
		).Run()
	}
	return nil
}

// RemoveRule deletes both inbound and outbound firewall rules.
func RemoveRule() {
	exec.Command("netsh", "advfirewall", "firewall", "delete", "rule",
		"name="+ruleName, "protocol=TCP", "dir=in").Run()
	exec.Command("netsh", "advfirewall", "firewall", "delete", "rule",
		"name="+ruleName+"-out", "protocol=TCP", "dir=out").Run()
}
