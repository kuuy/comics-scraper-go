package scrapers

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/scrapers/wnacg"
)

func NewWnaCGCommand() *cli.Command {
  return &cli.Command{
    Name:  "wnacg",
    Usage: "",
    Subcommands: []*cli.Command{
      wnacg.NewComicsCommand(),
      wnacg.NewMediaCommand(),
      wnacg.NewTasksCommand(),
    },
  }
}
