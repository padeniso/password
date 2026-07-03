package main

import (
	"demo/password/account"
	"fmt"

	"github.com/fatih/color"
)

func main() {
	vault := account.NewVault()
	variant := getMenu()
	switch variant {
	case 1:
		createAccount(vault)
	case 2:
		findAccount(vault)
	case 3:
		deleteAccount(vault)
	case 4:
		break
	}

}

func findAccount(vault *account.Vault) {
	url := promptData("Введите URL для поиска")
	accounts := vault.FindAccountByUrl(url)
	for _, account := range accounts {
		account.Output()

	}

}

func deleteAccount(vault *account.Vault) {
	url := promptData("Введите URL для удаления")
	isDeleted := vault.DeleteAccountByUrl(url)
	if isDeleted {
		color.Green("Удалено")
	} else {
		color.Red("Не найдено")
	}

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

func createAccount(vault *account.Vault) {
	login := promptData("Enter the login: ")
	password := promptData("Enter the password: ")
	url := promptData("Enter the URL: ")
	myAccount, err := account.NewAccount(login, password, url)
	if err != nil {
		fmt.Println("Incorrect URL or login format")
		return
	}
	vault = account.NewVault()
	vault.AddAccount((*myAccount))

}

func promptData(prompt string) (res string) {
	// for i, line := range prompt {
	// 	if i == len(prompt)-1 {
	// 		fmt.Printf("%v: ", line)
	// 	} else {
	// 		fmt.Println(line)
	// 	}
	// }
	fmt.Println(prompt)
	fmt.Scanln(&res)
	return res
}
