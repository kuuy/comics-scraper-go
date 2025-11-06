package commands

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/scrapers"
)

func NewScrapersCommand() *cli.Command {
  return &cli.Command{
    Name:  "scrapers",
    Usage: "",
    Subcommands: []*cli.Command{
      scrapers.New18ComicBoxCommand(),
      scrapers.New18PCommand(),
      scrapers.NewComicBoxCommand(),
      scrapers.NewWnaCGCommand(),
      scrapers.NewHanime1Command(),
      scrapers.NewJ7tuCommand(),
    },
  }
}
