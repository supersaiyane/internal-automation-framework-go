package cmd

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"text/tabwriter"
	"github.com/spf13/cobra"
)

var menuCmd = &cobra.Command{ Use: "menu", Short: "Show a concise menu of commands with usage and descriptions", Run: func(cmd *cobra.Command, args []string) { printMenu(rootCmd) } }
var helpMenuCmd = &cobra.Command{ Use: "menu", Short: "Show a concise menu of commands with usage and descriptions", Run: func(cmd *cobra.Command, args []string) { printMenu(rootCmd) } }

func init() {
	rootCmd.AddCommand(menuCmd)
	for _, c := range rootCmd.Commands() { if c.Name() == "help" { c.AddCommand(helpMenuCmd); break } }
}

func printMenu(r *cobra.Command) {
	rows := [][3]string{}
	var walk func(prefix string, c *cobra.Command)
	walk = func(prefix string, c *cobra.Command) {
		if !c.IsAvailableCommand() || c.Hidden { return }
		if c != r {
			usage := strings.TrimSpace(c.UseLine())
			desc := strings.TrimSpace(c.Short)
			cmdPath := strings.TrimSpace(c.CommandPath())
			rows = append(rows, [3]string{cmdPath, usage, desc})
		}
		for _, sc := range c.Commands() { walk(prefix+"  ", sc) }
	}
	walk("", r)
	sort.Slice(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })
	tw := tabwriter.NewWriter(os.Stdout, 2, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "COMMAND\tHOW TO USE\tDESCRIPTION")
	fmt.Fprintln(tw, "-------\t----------\t-----------")
	for _, row := range rows { fmt.Fprintf(tw, "%s\t%s\t%s\n", row[0], row[1], row[2]) }
	tw.Flush()
}
