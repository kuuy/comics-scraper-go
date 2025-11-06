package _8p

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/tasks/scrapers/18p/media"
)

func NewMediaCommand() *cli.Command {
  return &cli.Command{
    Name:  "media",
    Usage: "",
    Subcommands: []*cli.Command{
      media.NewPhotosCommand(),
    },
  }
}
