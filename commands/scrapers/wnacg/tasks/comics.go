package tasks

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/scrapers/wnacg/tasks/comics"
)

func NewComicsCommand() *cli.Command {
  return &cli.Command{
    Name:  "comics",
    Usage: "",
    Subcommands: []*cli.Command{
      comics.NewChaptersCommand(),
    },
  }
}
