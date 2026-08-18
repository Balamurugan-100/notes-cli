package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/bala/notes/internal/config"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "manage configuration",
}

var configGetCmd = &cobra.Command{
	Use:   "get [key]",
	Short: "get config value",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := getStore()
		if err != nil {
			return err
		}
		defer store.Close()

		db := store.DB()
		cfg := config.New(db)
		val, err := cfg.Get(args[0])
		if err != nil {
			return err
		}
		fmt.Println(val)
		return nil
	},
}

var configSetCmd = &cobra.Command{
	Use:   "set [key] [value]",
	Short: "set config value",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := getStore()
		if err != nil {
			return err
		}
		defer store.Close()

		db := store.DB()
		cfg := config.New(db)
		if err := cfg.Set(args[0], args[1]); err != nil {
			return err
		}
		fmt.Printf("set %s = %s\n", args[0], args[1])
		return nil
	},
}

var configListCmd = &cobra.Command{
	Use:   "list",
	Short: "list all config",
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := getStore()
		if err != nil {
			return err
		}
		defer store.Close()

		db := store.DB()
		cfg := config.New(db)
		configs, err := cfg.GetAll()
		if err != nil {
			return err
		}

		for k, v := range configs {
			fmt.Printf("%s = %s\n", k, v)
		}
		return nil
	},
}

func init() {
	configCmd.AddCommand(configGetCmd, configSetCmd, configListCmd)
	rootCmd.AddCommand(configCmd)
}
