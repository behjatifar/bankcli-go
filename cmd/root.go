package cmd

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:   "Bank Manager",
	Short: "Bank Manager CLI Application",
	Long:  "Bank Manager is a simple CLI tool to modify your bank account , deposit,withdraw,transactions and etc..",
}

func Execute() {
	cobra.CheckErr(rootCmd.Execute())
}

func init() {
	rootCmd.AddCommand(createCmd)
	rootCmd.AddCommand(loginCmd)
}
