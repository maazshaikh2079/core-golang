package auth

import (
	"github.com/fatih/color"
	"github.com/maazshaikh2079/core-golang/L26-Packages/src/models"
)

func SignUpUser(username, emailId, password, fullName string) models.User {

	user := models.User{
		Username: username,
		EmailId:  emailId,
		Password: password,
		FullName: fullName,
	}

	print("Signup User: ")
	color.Blue("%s", user)

	result := startSession()
	color.Green("%s", result)

	return user
}
