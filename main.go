package main

import (
	"fmt"
	"os"
	"github.com/spf13/cobra"
)

func main() {
	rootCmd := &cobra.Command{
		Use: "app",
		Short: "A simple CLI application",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Welcome to the app!")
		},
	}

	// Define sub-command and attach it to a parent
	helloCmd := &cobra.Command{
		Use: "hello",
		Short: "Greet the user",
		Run: func(cmd *cobra.Command, args []string) {
			name := "world"
			greeting, err := cmd.Flags().GetString("greeting")  // Read the flag value
			if err != nil { os.Exit(1) }

			if len(args) > 0 {
				name = args[0]
			}

			fmt.Printf("%s %s\n", greeting, name)
		},
	}

	helloCmd.Flags().StringP("greeting", "g", "Hello", "Custom greeting")
	if err := helloCmd.MarkFlagRequired("greeting"); err != nil { panic(err) }
	rootCmd.AddCommand(helloCmd)

	if err := rootCmd.Execute(); err != nil {  // Statement (define the variable) precede the conditional here
		fmt.Println(err)
		os.Exit(1)
	}
}