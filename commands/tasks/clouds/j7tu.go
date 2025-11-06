package clouds

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/tasks/clouds/j7tu"
)

func NewJ7tuCommand() *cli.Command {
  return &cli.Command{
    Name:  "j7tu",
    Usage: "",
    Subcommands: []*cli.Command{
      j7tu.NewMediaCommand(),
    },
  }
}
