package cmd

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"tg-mtproxy/internal/config"

	"github.com/spf13/cobra"
)

var genSecretCmd = &cobra.Command{
	Use:   "gen-secret",
	Short: "Generate a new random secret and save it to config",
	RunE: func(_ *cobra.Command, _ []string) error {
		raw := make([]byte, 16)
		if _, err := rand.Read(raw); err != nil {
			return err
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}
		cfg.Secret = hex.EncodeToString(raw)
		if err := cfg.Save(); err != nil {
			return err
		}

		fmt.Printf("New secret : %s\n", cfg.Secret)
		fmt.Printf("Link (dd)  : %s\n", cfg.TelegramLink())
		return nil
	},
}
