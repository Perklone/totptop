package main

import (
	"fmt"
	"os"

	"github.com/perklone/totptop/pkg/totp"
)

func main() {
	token, err := totp.GenerateToken(os.Args[1])
	if err != nil {
		fmt.Println("Failed to print")
		return
	}

	fmt.Println(token)
}