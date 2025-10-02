package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

type Account struct {
	CodeMeli     string
	FullName     string
	CardNumber   string
	Balance      int
	Transactions []Transactions
}

type Transactions struct {
	Type   string
	Amount int
	From   string
	To     string
}

// storing accounts in memory system
var Accounts = make(map[string]*Account)
var (
	codeMeli   string
	fullName   string
	cardNumber string
	balance    int
)
var createCmd = &cobra.Command{
	Use:   "Create --CodeMeli value ,--FullName value,--CardNumber value,--Balance value",
	Short: "Create a NewAccount",
	Long:  "Create a New Bank Account with User Information.",
	Run: func(cmd *cobra.Command, args []string) {
		// creating account with Create function parameters initilized before cause geting value from flags
		// and after that we pass values from flags to function
		acc := createAccount(codeMeli, fullName, cardNumber, balance)
		// in-memory saving (we store user-data into an map)
		Accounts[acc.CodeMeli] = acc
		fmt.Printf("Account created for %s with balance %d\n", acc.FullName, acc.Balance)
	},
}

func init() {
	createCmd.Flags().StringVar(&codeMeli, "codemeli", "", "User National ID")
	createCmd.Flags().StringVar(&fullName, "fullname", "", "User FullName")
	createCmd.Flags().StringVar(&cardNumber, "card", "", "User Card Number")
	createCmd.Flags().IntVar(&balance, "balance", 10000, "Initial balance")

	// required Flags
	createCmd.MarkFlagRequired("codemeli")
	createCmd.MarkFlagRequired("fullname")
	createCmd.MarkFlagRequired("card")

	acc := createAccount("105117", "amirmahdi behjatifar", "8906", 10000)
	// in-memory saving (we store user-data into an map)
	Accounts["105117"] = acc
}

func createAccount(codeMeli string, fullName string, cardNumber string, balance int) (acc *Account) {
	acc = &Account{
		CodeMeli:   codeMeli,
		FullName:   fullName,
		CardNumber: cardNumber,
		Balance:    balance,
	}
	return acc
}
