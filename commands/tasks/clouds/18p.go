package clouds

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/tasks/clouds/18p"
)

func New18PCommand() *cli.Command {
  return &cli.Command{
    Name:  "18p",
    Usage: "",
    Subcommands: []*cli.Command{
      _8p.NewMediaCommand(),
    },
  }
}
