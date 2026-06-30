package main

import (
	"demo/password/account"
	"demo/password/files"
	"fmt"
)

func main() {
	variant := getMenu()
	switch variant {
	case 1:
		createAccount()
	case 2:
		findAccount()
	case 3:
		deleteAccount()
	case 4:
		break
	}

}

func findAccount() {

}

func deleteAccount() {

}

func getMenu() int {
	variant := 0
	for {
		fmt.Println("Please, make your choice:")
		fmt.Println("1. Create a new account")
		fmt.Println("2. Find an account")
		fmt.Println("3. Delete an account")
		fmt.Println("4. Exit")
		fmt.Scan(&variant)
		if variant <= 0 || variant > 4 {
			continue
		} else {
			break
		}
	}
	return variant
}

func createAccount() {
	login := promptData("Enter the login: ")
	password := promptData("Enter the password: ")
	url := promptData("Enter the URL: ")
	myAccount, err := account.NewAccount(login, password, url)
	if err != nil {
		fmt.Println("Incorrect URL or login format")
		return
	}
	file, err := myAccount.ToBytes()
	if err != nil {
		fmt.Println("Unable to transform to JSON")
		return
	}
	files.WriteFile(file, "data.json")

}

func promptData(prompt string) string {
	fmt.Print(prompt + ": ")
	var res string
	fmt.Scanln(&res)
	return res
}
