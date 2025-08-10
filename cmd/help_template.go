package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// This file augments the root help output to also show
// a flat quick menu listing all commands with usage & description.
//
// It works by wrapping the default HelpFunc so that the original help text
// is shown first, and then our custom menu output is appended.

func init() {
	// Get whatever help func Cobra is using right now.
	hf := rootCmd.HelpFunc()

	// Wrap it to print our custom menu after the default help output.
	rootCmd.SetHelpFunc(func(c *cobra.Command, args []string) {
		// Call original help output.
		hf(c, args)

		// Add an extra section for quick menu display.
		fmt.Println()
		fmt.Println("Command quick menu (flat):")
		fmt.Println("--------------------------")
		printMenu(rootCmd) // This should already exist in cmd/menu.go
	})
}
