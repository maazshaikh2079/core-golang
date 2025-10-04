package main

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/maazshaikh2079/core-golang/L26-Packages/src/auth"
)

func main() {

	user := auth.SignUpUser("maazshaikh2079", "maazshaikh2079@gmail.com", "********", "Maaz Arif Shaikh")
	// Signup User: {maazshaikh2079 ...}
	// session started...
	fmt.Println()

	fmt.Println("User details:-")
	print("Username  : ")
	color.Blue("%s", user.Username)
	// Username  : maazshaikh2079
	print("EmailId   : ")
	color.Blue("%s", user.EmailId)
	// EmailId   : maazshaikh2079@gmail.com
	print("Full Name : ")
	color.Blue("%s", user.FullName)
	// Full Name : Maaz Arif Shaikh
}

// output:
// Signup User: {maazshaikh2079 maazshaikh2079@gmail.com ******** Maaz Arif Shaikh}
// session started...

// User details:-
// Username  : maazshaikh2079
// EmailId   : maazshaikh2079@gmail.com
// Full Name : Maaz Arif Shaikh
