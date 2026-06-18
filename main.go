package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	fmt.Println(generatePassword(8))

}

func generatePassword(n int) (newPassword string) {
	var letterRunes = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890!@#$&")
	res := make([]rune, n)
	for i := range res {
		res[i] = letterRunes[rand.IntN(len(letterRunes))]
	}
	return string(res)

}
