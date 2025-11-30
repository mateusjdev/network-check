package internal

import (
	"fmt"

	"github.com/spf13/cobra"
)

const ApplicationName = "Network Test"

var ApplicationVersion = "build from source"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number of the application",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("%s - %s\n", ApplicationName, ApplicationVersion)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
