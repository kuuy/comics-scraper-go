package tasks

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/tasks/scrapers"
)

func NewScrapersCommand() *cli.Command {
  return &cli.Command{
    Name:  "scrapers",
    Usage: "",
    Subcommands: []*cli.Command{
      scrapers.New18ComicCommand(),
      scrapers.New18PCommand(),
      scrapers.NewComicBoxCommand(),
      scrapers.NewWnaCGCommand(),
      scrapers.NewHanime1Command(),
      scrapers.NewJ7tuCommand(),
    },
  }
}
