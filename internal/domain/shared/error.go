package shared

import (
	"errors"
	"fmt"
)

var (
	ErrNoData = errors.New("no data")
)

func CustomErrorMessage(errorMessage string, menu string, functionName string) string {
	/*
		- errorMessage: contains of error message to be displayed

		- menu: contains of menu name, such as: country, material request, etc

		- functionName: contains of function name of the error, such as: CREATE, UPDATE, etc
	*/
	return fmt.Sprintf("%s %s %s", errorMessage, menu, functionName)
}
