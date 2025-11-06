package scrapers

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/tasks/scrapers/j7tu"
)

func NewJ7tuCommand() *cli.Command {
  return &cli.Command{
    Name:  "j7tu",
    Usage: "",
    Subcommands: []*cli.Command{
      j7tu.NewComicsCommand(),
      j7tu.NewMediaCommand(),
      j7tu.NewCommentsCommand(),
    },
  }
}
