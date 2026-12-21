// Command audiofonyx runs the Audiofonyx self-hosted music server.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/kiwinho/audiofonyx/internal/app"
	"github.com/kiwinho/audiofonyx/internal/buildinfo"
	"github.com/kiwinho/audiofonyx/internal/config"
	"github.com/kiwinho/audiofonyx/internal/database"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "audiofonyx:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) > 0 && args[0] == "release-launcher" {
		if len(args) != 1 {
			return errors.New("usage: audiofonyx release-launcher")
		}
		return buildinfo.WriteReleaseLauncher(stdout)
	}
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}

	flags := flag.NewFlagSet("audiofonyx", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: audiofonyx [flags]")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Runs the Audiofonyx self-hosted music server.")
		fmt.Fprintln(stderr)
		flags.PrintDefaults()
	}

	addr := flags.String("addr", cfg.HTTPAddr, "HTTP listen address (env "+config.EnvHTTPAddr+")")
	dataDir := flags.String("data-dir", cfg.DataDir, "directory for the database and state (env "+config.EnvDataDir+")")
	logLevel := flags.String("log-level", cfg.LogLevel, "debug, info, warn or error (env "+config.EnvLogLevel+")")
	showVersion := flags.Bool("version", false, "print version and exit")
	showMigrationDigest := flags.Bool("migration-digest", false, "print the embedded migration identity and exit")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *showVersion {
		fmt.Fprintln(stdout, buildinfo.String())
		return nil
	}

	if *showMigrationDigest {
		digest, err := database.MigrationDigest()
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, digest)
		return nil
	}

	cfg.HTTPAddr = *addr
	cfg.DataDir = *dataDir
	cfg.LogLevel = strings.ToLower(*logLevel)
	if err := cfg.Validate(); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return app.Run(ctx, cfg)
}
