package cmd

import (
	"io/fs"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "livt",
	Short: "Your product's living text — context for AI.",
	Long: `Your product's living text — context for AI.

Each command's --help says what it takes. Every other detail lives where it
cannot drift from what it describes: https://boykush.github.io/livt/reference.html
says where. livt help glossary says what livt's own words mean.`,
}

// Execute runs livt. own holds the parts of livt's own repository that are built
// into the binary, for the commands that explain livt itself.
func Execute(own fs.FS) error {
	rootCmd.AddCommand(newGlossaryCmd(own))
	return rootCmd.Execute()
}
