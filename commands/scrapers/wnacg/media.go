package wnacg

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/scrapers/wnacg/media"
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
