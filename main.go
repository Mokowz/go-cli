package main

import (
	"fmt"
	"mokowz/cli/cmd"
	"os"
)

func main() {
	if err := cmd.NewRootCmd().Execute(); err != nil {  // Statement (define the variable) precede the conditional here
		fmt.Println(err)
		os.Exit(1)
	}
}