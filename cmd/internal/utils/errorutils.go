package utils

import (
	"fmt"
)

func ErrorExit(err error) {
	if err != nil {
		panic(fmt.Sprintf("ERROR: %v", err))
	}
}