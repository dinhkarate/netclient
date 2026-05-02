package cmd

import (
	"fmt"

	"github.com/dinhkarate/netclient/functions"
	"github.com/spf13/cobra"
)

// useCmd represents the use command
var useCmd = &cobra.Command{
	Use:   "use version",
	Args:  cobra.ExactArgs(1),
	Short: "use a specific version of fomiclient",
	Long: `use a specific version of fomiclient if available
For example:- fomiclient use v0.18.0`,
	Run: func(cmd *cobra.Command, args []string) {
		skip, err := functions.UseVersion(args[0], true)
		if skip {
			fmt.Printf("skipping use version inside container, update the container image instead (version: %s)\n", args[0])
		} else if err != nil {
			fmt.Println("Error using specified version: ", err.Error())
		}
	},
}

func init() {
	rootCmd.AddCommand(useCmd)
}
