package cmd

import (
	"github.com/astrovskyd/migratigo/pkg/config"
	"github.com/spf13/cobra"
)

// migrateCmd represents the migrate command
var migrateCmd = &cobra.Command{
	Use:        "migrate",
	Aliases:    []string{"m"},
	SuggestFor: nil,
	Short:      "Applies migrations to database",
	GroupID:    "",
	Long: `Applies migrations to database, uses database connection string environment variable. 
Make sure you called init before applying migrations.`,
	Example:                "migratigo migrate",
	ValidArgs:              nil,
	ValidArgsFunction:      nil,
	Args:                   nil,
	ArgAliases:             nil,
	BashCompletionFunction: "",
	Annotations:            nil,
	Version:                "0.0.1",
	RunE: func(cmd *cobra.Command, args []string) error {
		_, err := config.New()
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(migrateCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// migrateCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// migrateCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
