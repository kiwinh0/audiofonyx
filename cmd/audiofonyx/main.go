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
	"strconv"
	"strings"
	"syscall"

	"github.com/kiwinho/audiofonyx/internal/app"
	"github.com/kiwinho/audiofonyx/internal/buildinfo"
	"github.com/kiwinho/audiofonyx/internal/config"
	"github.com/kiwinho/audiofonyx/internal/database"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if restart, ok := errors.AsType[*app.RestartError](err); ok {
			err = syscall.Exec(restart.Executable, os.Args, os.Environ())
		}
		fmt.Fprintln(os.Stderr, "audiofonyx:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) > 0 && args[0] == "migration-prefix-digest" {
		if len(args) != 2 {
			return errors.New("usage: audiofonyx migration-prefix-digest <schema version>")
		}
		version, err := strconv.Atoi(args[1])
		if err != nil || version <= 0 {
			return errors.New("invalid migration version")
		}
		digest, err := database.MigrationDigestThrough(version)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(stdout, digest)
		return err
	}
	if len(args) > 0 && args[0] == "verify-migration-clone" {
		if len(args) != 2 {
			return errors.New("usage: audiofonyx verify-migration-clone <private candidate.db>")
		}
		return verifyMigrationClone(args[1], stdout)
	}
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
	showNativeCapabilities := flags.Bool("native-capabilities", false, "print supported native installer features and exit")
	prepareTools := flags.Bool("prepare-tools", false, "prepare recommended media tools in the configured data directory and exit")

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

	if *showNativeCapabilities {
		fmt.Fprintln(stdout, "browser-setup-v1 prepare-tools-v1")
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
	if *prepareTools {
		report, err := app.PrepareTools(ctx, cfg.DataDir)
		for _, diagnostic := range report.Tools {
			if diagnostic.OK {
				fmt.Fprintf(stdout, "%s %s (%s)\n", diagnostic.Tool, diagnostic.Version, diagnostic.Source)
			} else {
				fmt.Fprintf(stderr, "%s: %s\n", diagnostic.Tool, diagnostic.Error)
			}
		}
		return err
	}
	return app.Run(ctx, cfg)
}
