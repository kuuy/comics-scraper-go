package scrapers

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/tasks/scrapers/comicbox"
)

func NewComicBoxCommand() *cli.Command {
  return &cli.Command{
    Name:  "comicbox",
    Usage: "",
    Subcommands: []*cli.Command{
      comicbox.NewComicsCommand(),
      comicbox.NewMediaCommand(),
    },
  }
}
