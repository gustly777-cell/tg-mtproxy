package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"tg-mtproxy/internal/config"
	"tg-mtproxy/internal/stats"

	"github.com/spf13/cobra"
)

var countCmd = &cobra.Command{
	Use:   "count",
	Short: "Show number of active proxy connections",
	RunE: func(_ *cobra.Command, _ []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		body, err := mgmtGET(stats.MgmtPort(cfg.Port), "/count")
		if err != nil {
			return err
		}
		var result map[string]int64
		if err := json.Unmarshal(body, &result); err != nil {
			return err
		}
		fmt.Printf("Active connections: %d\n", result["active"])
		return nil
	},
}

var connectionsCmd = &cobra.Command{
	Use:   "connections",
	Short: "List active proxy connections",
	RunE: func(_ *cobra.Command, _ []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		body, err := mgmtGET(stats.MgmtPort(cfg.Port), "/connections")
		if err != nil {
			return err
		}
		var list []stats.ConnInfo
		if err := json.Unmarshal(body, &list); err != nil {
			return err
		}
		if len(list) == 0 {
			fmt.Println("No active connections.")
			return nil
		}
		fmt.Printf("%-20s  %5s  %3s  %s\n", "IP", "CONNS", "DC", "SINCE")
		for _, c := range list {
			fmt.Printf("%-20s  %5d  %3d  %s\n", c.IP, c.Count, c.DC, c.Since)
		}
		return nil
	},
}

var disconnectCmd = &cobra.Command{
	Use:   "disconnect <ip>",
	Short: "Disconnect all connections from an IP",
	Args:  cobra.ExactArgs(1),
	RunE: func(_ *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		body, err := mgmtPOST(stats.MgmtPort(cfg.Port), "/disconnect/"+args[0])
		if err != nil {
			return err
		}
		var result map[string]int
		if err := json.Unmarshal(body, &result); err != nil {
			return err
		}
		fmt.Printf("Disconnected %d connection(s) from %s\n", result["disconnected"], args[0])
		return nil
	},
}

var banCmd = &cobra.Command{
	Use:   "ban <ip>",
	Short: "Ban an IP and close its connections",
	Args:  cobra.ExactArgs(1),
	RunE: func(_ *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		body, err := mgmtPOST(stats.MgmtPort(cfg.Port), "/ban/"+args[0])
		if err != nil {
			return err
		}
		var result map[string]int
		if err := json.Unmarshal(body, &result); err != nil {
			return err
		}
		fmt.Printf("Banned %s — disconnected %d connection(s)\n", args[0], result["disconnected"])
		return nil
	},
}

var unbanCmd = &cobra.Command{
	Use:   "unban <ip>",
	Short: "Remove a ban",
	Args:  cobra.ExactArgs(1),
	RunE: func(_ *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		body, err := mgmtDELETE(stats.MgmtPort(cfg.Port), "/ban/"+args[0])
		if err != nil {
			return err
		}
		var result map[string]bool
		if err := json.Unmarshal(body, &result); err != nil {
			return err
		}
		if result["unbanned"] {
			fmt.Printf("Unbanned %s\n", args[0])
		} else {
			fmt.Printf("%s was not banned\n", args[0])
		}
		return nil
	},
}

var bansCmd = &cobra.Command{
	Use:   "bans",
	Short: "List all banned IPs",
	RunE: func(_ *cobra.Command, _ []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		body, err := mgmtGET(stats.MgmtPort(cfg.Port), "/bans")
		if err != nil {
			return err
		}
		var list []string
		if err := json.Unmarshal(body, &list); err != nil {
			return err
		}
		if len(list) == 0 {
			fmt.Println("No banned IPs.")
			return nil
		}
		for _, ip := range list {
			fmt.Println(ip)
		}
		return nil
	},
}

func mgmtGET(port int, path string) ([]byte, error) {
	return mgmtDo("GET", port, path)
}

func mgmtPOST(port int, path string) ([]byte, error) {
	return mgmtDo("POST", port, path)
}

func mgmtDELETE(port int, path string) ([]byte, error) {
	return mgmtDo("DELETE", port, path)
}

func mgmtDo(method string, port int, path string) ([]byte, error) {
	url := fmt.Sprintf("http://127.0.0.1:%d%s", port, path)
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("management API not reachable (is the proxy running?): %w", err)
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}
