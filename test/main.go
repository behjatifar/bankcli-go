package main

import (
	"fmt"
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

var Accounts = make(map[string]*Account)

func main() {
	userAccount := createAccount("105117", "Amirmahdi Behjatifar", "60378906", 10000000)
	userAccount2 := createAccount("105114", "Arsalan Behjatifar", "60376463", 10000000)
	Accounts["105117"] = userAccount
	Accounts["105114"] = userAccount2
	// accounts{acc.CardNumber} = &acc
	fmt.Printf("Account created for %s with balance %d\n", userAccount.FullName, userAccount.Balance)

	for index, _ := range Accounts {
		fmt.Println(index)
	}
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
