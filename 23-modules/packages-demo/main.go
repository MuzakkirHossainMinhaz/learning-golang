package main

import (
	"fmt"

	"learning-golang/modules/packages-demo/auth"
	"learning-golang/modules/packages-demo/user"
)

func main() {
	fmt.Println("A module can contain and connect multiple packages.")

	auth.LoginWithCredentials("minhaz")
	fmt.Println("Session:", auth.GetSession())

	profile := user.User{
		Name:  "Minhaz",
		Email: "minhaz@example.com",
	}
	fmt.Printf("Profile: %+v\n", profile)
}
