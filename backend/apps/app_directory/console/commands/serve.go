package commands

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"centralize-directory/packages/pkg/framework"
)

type ServeCommand struct{}

func NewServeCommand() *ServeCommand { return &ServeCommand{} }

func (s *ServeCommand) Short() string { return "serve the directory API" }

func (s *ServeCommand) Setup(_ *cobra.Command) {}

func (s *ServeCommand) Run() framework.CommandRunner {
	return func(server *http.Server) {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()

		go func() {
			log.Printf("directory listening on %s", server.Addr)
			if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				log.Fatalf("HTTP server error: %v", err)
			}
		}()

		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown: %v", err)
		}
	}
}
