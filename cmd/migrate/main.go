package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres"
)

func main() {
	dir := flag.String("dir", "migrations", "migrations directory")
	timeout := flag.Duration("timeout", 30*time.Second, "migration timeout")
	flag.Parse()

	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: migrate [-dir migrations] up|down|status")
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	err := postgres.Migrate(ctx, os.Getenv("DATABASE_URL"), *dir, flag.Arg(0), os.Stdout)
	switch {
	case errors.Is(err, postgres.ErrNoMigrations):
		fmt.Println("postgres: no migrations yet")
	case err != nil:
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
