package main

import (
	"fmt"
	"log"
	"os"

	"github.com/urfave/cli/v2"
)

// Config holds all configuration values, populated from flags/env vars
type Config struct {
	NexusURL       string
	NexusUser      string
	NexusPass      string
	NexusRepo      string
	ReposiliteURL  string
	ReposiliteUser string
	ReposilitePass string
	ReposiliteRepo string
	DBPath         string
}

func main() {
	var cfg Config

	app := &cli.App{
		Name:  "nexus2reposilite",
		Usage: "Migrate repositories from Nexus 3 to Reposilite using BoltDB caching",
		Flags: []cli.Flag{
			// --- Nexus Configs ---
			&cli.StringFlag{
				Name:        "nexus-url",
				Aliases:     []string{"n"},
				Value:       "http://localhost:8081",
				Usage:       "Nexus 3 Base URL",
				EnvVars:     []string{"NEXUS_URL"},
				Destination: &cfg.NexusURL,
			},
			&cli.StringFlag{
				Name:        "nexus-user",
				Value:       "admin",
				Usage:       "Nexus 3 Username",
				EnvVars:     []string{"NEXUS_USER"},
				Destination: &cfg.NexusUser,
			},
			&cli.StringFlag{
				Name:        "nexus-pass",
				Usage:       "Nexus 3 Password",
				EnvVars:     []string{"NEXUS_PASS"},
				Destination: &cfg.NexusPass,
			},
			&cli.StringFlag{
				Name:        "nexus-repo",
				Usage:       "Nexus 3 Repository Name (required)",
				EnvVars:     []string{"NEXUS_REPO"},
				Destination: &cfg.NexusRepo,
			},

			// --- Reposilite Configs ---
			&cli.StringFlag{
				Name:        "reposilite-url",
				Aliases:     []string{"r"},
				Value:       "http://localhost:8080",
				Usage:       "Reposilite Base URL",
				EnvVars:     []string{"REPOSILITE_URL"},
				Destination: &cfg.ReposiliteURL,
			},
			&cli.StringFlag{
				Name:        "reposilite-user",
				Value:       "manager",
				Usage:       "Reposilite Access Token Name",
				EnvVars:     []string{"REPOSILITE_USER"},
				Destination: &cfg.ReposiliteUser,
			},
			&cli.StringFlag{
				Name:        "reposilite-pass",
				Usage:       "Reposilite Access Token Secret",
				EnvVars:     []string{"REPOSILITE_PASS"},
				Destination: &cfg.ReposilitePass,
			},
			&cli.StringFlag{
				Name:        "reposilite-repo",
				Usage:       "Reposilite Destination Repository Name",
				EnvVars:     []string{"REPOSILITE_REPO"},
				Destination: &cfg.ReposiliteRepo,
			},

			// --- DB Config ---
			&cli.StringFlag{
				Name:        "db",
				Aliases:     []string{"d"},
				Value:       "migration.db",
				Usage:       "BoltDB File Path",
				EnvVars:     []string{"MIGRATION_DB"},
				Destination: &cfg.DBPath,
			},
		},
		Commands: []*cli.Command{
			{
				Name:  "fetch",
				Usage: "Fetch assets metadata from Nexus 3 and store in BoltDB",
				Action: func(c *cli.Context) error {
					repo := getArgOrConfig(c, 0, cfg.NexusRepo)
					if repo == "" {
						return fmt.Errorf("nexus repository name is required (set NEXUS_REPO env or pass as argument)")
					}
					cfg.NexusRepo = repo
					return runFetch(cfg)
				},
			},
			{
				Name:  "migrate",
				Usage: "Migrate cached assets from BoltDB to Reposilite",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:  "skip-fetch",
						Usage: "Skip fetching metadata from Nexus before migration",
					},
				},
				Action: func(c *cli.Context) error {
					nexusRepo := getArgOrConfig(c, 0, cfg.NexusRepo)
					reposiliteRepo := getArgOrConfig(c, 1, cfg.ReposiliteRepo)

					// Fallback: if Reposilite repo is not specified, use the same name as Nexus repo
					if reposiliteRepo == "" && nexusRepo != "" {
						reposiliteRepo = nexusRepo
					}

					if nexusRepo == "" || reposiliteRepo == "" {
						return fmt.Errorf("both NEXUS_REPO and REPOSILITE_REPO must be specified via ENV or arguments")
					}

					cfg.NexusRepo = nexusRepo
					cfg.ReposiliteRepo = reposiliteRepo

					if !c.Bool("skip-fetch") {
						if err := runFetch(cfg); err != nil {
							return err
						}
					}
					return runMigrate(cfg)
				},
			},
			{
				Name:  "status",
				Usage: "Show current migration status in BoltDB",
				Action: func(c *cli.Context) error {
					repo := getArgOrConfig(c, 0, cfg.NexusRepo)
					if repo == "" {
						return fmt.Errorf("nexus repository name is required (set NEXUS_REPO env or pass as argument)")
					}
					cfg.NexusRepo = repo
					return showStatus(cfg)
				},
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}

// getArgOrConfig returns the positional argument at index if present,
// otherwise falls back to the config (env/flag) value
func getArgOrConfig(c *cli.Context, index int, fallback string) string {
	if c.NArg() > index {
		return c.Args().Get(index)
	}
	return fallback
}
