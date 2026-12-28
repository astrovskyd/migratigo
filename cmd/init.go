package cmd

import (
	"github.com/astrovskyd/migratigo/pkg/config"
	"github.com/spf13/cobra"
)

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init <db_url> <migrations_dir>",
	Short: "Initialize migratigo",
	Long: `Creates migratigo supporting files,
creates migrations table in database`,
	Version: "0.0.1",
	RunE: func(cmd *cobra.Command, args []string) error {
		return config.Initialize(args[0], args[1])
	},
	Args: cobra.ExactArgs(2),
}

func init() {
	rootCmd.AddCommand(initCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// initCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// initCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
