package main

import (
	"fmt"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	// Replace with actual hash and password when running
	hash := "$2a$10$EdJLVfhnCMmaX5yJSaPc1.dqyddaHfV8bmadepRvpNZppKw2X.Gp."
	password := "Password123!"

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		fmt.Println("COMPARE_FAILED:", err)
	} else {
		fmt.Println("COMPARE_OK")
	}
}
