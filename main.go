package main

import (
	"context"
	_ "embed" // required for embed
	"fmt"
	"os"
	"path/filepath"
	"sato/src/ai"
	"sato/src/arm"
	"sato/src/cf"
	"sato/src/promote"
	"sato/src/see"
	"sato/src/version"
	"sort"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v2"
)

//goland:noinspection GoLinter
func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var file string

	var destination string

	var resource string

	var flip bool

	var aiFallback bool

	aiFlag := &cli.BoolFlag{
		Name:        "ai-fallback",
		Usage:       "use Claude for resource types with no template (needs ANTHROPIC_API_KEY, or ANTHROPIC_VERTEX_PROJECT_ID and CLOUD_ML_REGION for Vertex)",
		Destination: &aiFallback,
	}

	app := &cli.App{
		EnableBashCompletion: true,
		Flags:                []cli.Flag{},
		Commands: []*cli.Command{
			{
				Name:  "parse",
				Usage: "translate CFN to Terraform",
				Action: func(*cli.Context) error {
					var opts []cf.Option
					if aiFallback {
						opts = append(opts, cf.WithAIFallback(ai.NewClaude()))
					}

					opts = append(opts, cf.WithContext(ctx))

					err := cf.Parse(file, destination, opts...)
					if err != nil {
						log.Error().Msgf("%v", err.Error())

						return err
					}

					return nil
				},
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:        "file",
						Aliases:     []string{"f"},
						Usage:       "Cloudformation file to parse",
						Required:    true,
						Destination: &file,
					},
					&cli.StringFlag{
						Name:        "destination",
						Aliases:     []string{"d"},
						Usage:       "Destination to write Terraform",
						Value:       ".sato",
						Destination: &destination,
					},
					aiFlag,
				},
			},
			{
				Name:      "version",
				Aliases:   []string{"v"},
				Usage:     "Outputs the application version",
				UsageText: "sato version",
				Action: func(*cli.Context) error {
					//goland:noinspection GoLinter
					fmt.Println(version.Version)

					return nil
				},
			},
			{
				Name:  "bisect",
				Usage: "translate ARM to Terraform",
				Action: func(*cli.Context) error {
					var opts []arm.Option
					if aiFallback {
						opts = append(opts, arm.WithAIFallback(ai.NewClaude()))
					}

					opts = append(opts, arm.WithContext(ctx))

					err := arm.Parse(file, destination, opts...)
					if err != nil {
						log.Error().Msgf("%v", err.Error())

						return err
					}

					return nil
				},
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:        "file",
						Aliases:     []string{"f"},
						Usage:       "Arm file to parse",
						Required:    true,
						Destination: &file,
					},
					&cli.StringFlag{
						Name:        "destination",
						Aliases:     []string{"d"},
						Usage:       "Destination to write Terraform",
						Value:       ".sato",
						Destination: &destination,
					},
					aiFlag,
				},
			},
			{
				Name:  "see",
				Usage: "shows equivalent Terraform resource or the reverse",
				Action: func(*cli.Context) error {
					result, err := see.Lookup(resource, flip)
					if result == nil {
						//goland:noinspection GoLinter
						return fmt.Errorf("see failed with error %w", err)
					}

					fmt.Print(*result)

					fmt.Print("\n")

					return err
				},
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:        "resource",
						Aliases:     []string{"r"},
						Usage:       "target resource for conversion",
						Required:    true,
						Destination: &resource,
					},
					&cli.BoolFlag{
						Name:        "flip",
						Aliases:     []string{"f"},
						Usage:       "reverse the lookup",
						Required:    false,
						Destination: &flip,
					},
				},
			},
			{
				Name:      "promote",
				Usage:     "install an AI-drafted template into src/ (maintainers only; run from repo root)",
				ArgsUsage: "<draft.template> <SourceType>",
				Flags: []cli.Flag{
					&cli.BoolFlag{Name: "pr", Usage: "open a GitHub PR via gh after editing"},
				},
				Action: func(c *cli.Context) error {
					if c.NArg() != 2 {
						return cli.Exit("usage: sato promote <draft.template> <SourceType>", 1)
					}
					draft, src := c.Args().Get(0), c.Args().Get(1)
					if err := promote.Run(draft, src, "."); err != nil {
						return err
					}
					log.Info().Msgf("promoted %s; run `go build ./...` to verify", filepath.Base(draft))
					if c.Bool("pr") {
						tfType := strings.TrimSuffix(filepath.Base(draft), ".template")

						return promote.OpenPR(".", src, tfType)
					}

					return nil
				},
			},
		},
		Name:     "sato",
		Usage:    "Translate Cloudformation or ARM to Terraform",
		Compiled: time.Time{},
		Authors:  []*cli.Author{{Name: "James Woolfenden", Email: "jim.wolf@duck.com"}},
		Version:  version.Version,
	}
	sort.Sort(cli.FlagsByName(app.Flags))
	sort.Sort(cli.CommandsByName(app.Commands))

	if err := app.Run(os.Args); err != nil {
		log.Fatal().Err(err).Msg("Sato failure")
	}
}
