package cmd

import (
	"fmt"
	"tg-mtproxy/internal/config"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current config and Telegram proxy link",
	RunE: func(_ *cobra.Command, _ []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		fmt.Printf("Config file : %s\n", config.ConfigPath())
		fmt.Printf("Port        : %d\n", cfg.Port)
		fmt.Printf("Secret      : %s\n", cfg.Secret)
		fmt.Printf("Type        : %s\n", cfg.SecretType)
		if cfg.Domain != "" {
			fmt.Printf("Domain      : %s\n", cfg.Domain)
		}
		fmt.Printf("\nTelegram link:\n%s\n", cfg.TelegramLink())
		return nil
	},
}
