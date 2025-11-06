package clouds

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/tasks/clouds/18comic"
)

func New18ComicCommand() *cli.Command {
  return &cli.Command{
    Name:  "18comic",
    Usage: "",
    Subcommands: []*cli.Command{
      _8comic.NewMediaCommand(),
    },
  }
}
