package main

import (
	"github.com/spf13/cobra"

	"centralize-directory/apps/app_directory/console"
)

var rootCmd = &cobra.Command{
	Use:              "directory",
	Short:            "Centralize directory service CLI",
	Long:             "Shared university and course directory. Run app:serve for the API, seed:run to load sample data.",
	TraverseChildren: true,
}

type App struct {
	*cobra.Command
}

func NewApp() App {
	cmd := App{Command: rootCmd}
	cmd.AddCommand(console.GetSubCommands(CommonModules)...)
	return cmd
}

var RootApp = NewApp()
