package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

type LoginUser struct {
	CardNumber string
	CodeMeli   string
}

var (
	userCardLogin string
	codeMeliLogin string
)

var loginCmd = &cobra.Command{
	Use:   "login --cardnumber value --codemeli value",
	Short: "For Login fillout the required Flags ",
	Long:  "Login into your bank Account with fill out the required information.",
	Run: func(cmd *cobra.Command, args []string) {
		var userData = LoginUser{CardNumber: userCardLogin, CodeMeli: codeMeliLogin}

		if userLogin(userData) {
			fmt.Printf("Login Into Account Successfully %s", userData.CardNumber)
		} else {
			fmt.Println(userData)
			fmt.Println("LOGIN Failed!.")
		}
	},
}

func init() {
	loginCmd.Flags().StringVar(&userCardLogin, "melilogin", "", "User National ID")
	loginCmd.Flags().StringVar(&codeMeliLogin, "cardlogin", "", "CardNumber of Bank Account")

	createCmd.MarkFlagRequired("melilogin")
	createCmd.MarkFlagRequired("cardlogin")
}

func userLogin(userData LoginUser) bool {
	fmt.Println(Accounts["105117"])
	fmt.Println(userData)
	for index := range Accounts {
		if Accounts[index].CardNumber == userData.CardNumber {
			fmt.Println(Accounts[index])
			if Accounts[index].CodeMeli == userData.CodeMeli {
				return true
			} else {
				return false
			}
		}
	}
	return false
}
