package commands

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/cobra"

	"centralize-directory/packages/pkg/framework"
)

type SeedCommand struct {
	file string
}

func NewSeedCommand() *SeedCommand { return &SeedCommand{} }

func (s *SeedCommand) Short() string { return "load seed SQL into the database" }

func (s *SeedCommand) Setup(cmd *cobra.Command) {
	cmd.Flags().StringVarP(&s.file, "file", "f", "seed/seed.sql", "SQL file to execute")
}

func (s *SeedCommand) Run() framework.CommandRunner {
	return func(pool *pgxpool.Pool) {
		sql, err := os.ReadFile(s.file)
		if err != nil {
			log.Fatal(err)
		}
		if _, err := pool.Exec(context.Background(), string(sql)); err != nil {
			log.Fatal(err)
		}
		log.Printf("seeded from %s", s.file)
	}
}
