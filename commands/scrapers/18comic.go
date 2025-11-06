package scrapers

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/scrapers/18comic"
)

func New18ComicBoxCommand() *cli.Command {
  return &cli.Command{
    Name:  "18comic",
    Usage: "",
    Subcommands: []*cli.Command{
      _8comic.NewComicsCommand(),
      _8comic.NewMediaCommand(),
      _8comic.NewTasksCommand(),
    },
  }
}
