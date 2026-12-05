package framework

import "github.com/spf13/cobra"

// CommandRunner is an fx.Invoke target; its params are resolved from the container.
type CommandRunner any

type Command interface {
	Short() string
	Setup(cmd *cobra.Command)
	Run() CommandRunner
}
