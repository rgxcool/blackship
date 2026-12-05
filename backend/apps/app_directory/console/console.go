package console

import (
	"context"
	"log"

	"github.com/spf13/cobra"
	"go.uber.org/fx"

	"centralize-directory/apps/app_directory/console/commands"
	"centralize-directory/packages/pkg/framework"
)

var cmds = map[string]framework.Command{
	"app:serve": commands.NewServeCommand(),
	"seed:run":  commands.NewSeedCommand(),
}

func GetSubCommands(opt fx.Option) []*cobra.Command {
	subCommands := make([]*cobra.Command, 0, len(cmds))
	for name, cmd := range cmds {
		subCommands = append(subCommands, WrapSubCommand(name, cmd, opt))
	}
	return subCommands
}

func WrapSubCommand(name string, cmd framework.Command, opt fx.Option) *cobra.Command {
	wrappedCmd := &cobra.Command{
		Use:   name,
		Short: cmd.Short(),
		Run: func(_ *cobra.Command, _ []string) {
			ctx := context.Background()
			app := fx.New(opt, fx.NopLogger, fx.Invoke(cmd.Run()))
			err := app.Start(ctx)
			defer func() {
				if stopErr := app.Stop(ctx); stopErr != nil {
					log.Fatal(stopErr)
				}
			}()
			if err != nil {
				log.Fatal(err)
			}
		},
	}
	cmd.Setup(wrappedCmd)
	return wrappedCmd
}
