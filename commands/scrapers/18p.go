package scrapers

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/scrapers/18p"
)

func New18PCommand() *cli.Command {
  return &cli.Command{
    Name:  "18p",
    Usage: "",
    Subcommands: []*cli.Command{
      _8p.NewComicsCommand(),
      _8p.NewMediaCommand(),
      _8p.NewTasksCommand(),
    },
  }
}
