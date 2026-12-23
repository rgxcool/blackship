package commands

import (
	"log"
	"os"

	"github.com/spf13/cobra"
	"gorm.io/gorm"

	"pkg/framework"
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
	return func(db *gorm.DB) {
		sql, err := os.ReadFile(s.file)
		if err != nil {
			log.Fatal(err)
		}
		// No args: the driver sends it as one simple-protocol query, so multi-statement files work.
		if err := db.Exec(string(sql)).Error; err != nil {
			log.Fatal(err)
		}
		log.Printf("seeded from %s", s.file)
	}
}
