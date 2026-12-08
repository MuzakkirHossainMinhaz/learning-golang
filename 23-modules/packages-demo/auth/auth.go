package auth

import "fmt"

func LoginWithCredentials(username string) {
	fmt.Printf("Logged in user: %s\n", username)
}

func GetSession() string {
	return extractSession()
}

func extractSession() string {
	return "active"
}
