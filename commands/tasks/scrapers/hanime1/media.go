package hanime1

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/tasks/scrapers/hanime1/media"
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
