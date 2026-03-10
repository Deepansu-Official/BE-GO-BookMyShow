package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/Deepansu-Official/BE-BOOKMYSHOW-GO/database/migrations"
	"github.com/Deepansu-Official/BE-BOOKMYSHOW-GO/internal/config"
	"github.com/pressly/goose/v3"
)

func main() {
	cfg := config.MustLoad()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	defer stop()

	flag.Parse()

	// Captures all words typed after the flags.
	// Example: in 'go run main.go up-to 2024', args would be ["up-to", "2024"].
	args := flag.Args()

	db, err := goose.OpenDBWithDriver("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("goose: failed to open DB: %v\n", err)
	}

	defer db.Close()

	// Sets the default command to "status"
	// so the app doesn't accidentally run migrations if you forget to type a command.
	command := "status"
	var commandArgs []string

	if len(args) > 0 {
		// If you provided an argument (like "up"), set it as the command.
		command = args[0]
		if len(args) > 1 {

			// If there are more arguments (like a Version), capture them as commandArgs.
			commandArgs = args[1:]
		}
	}

	if err := goose.RunContext(ctx, command, db, "database/migrations", commandArgs...); err != nil {
		log.Fatalf("goose %s: %v", command, err)
	}
}
