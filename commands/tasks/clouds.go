package tasks

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/tasks/clouds"
)

func NewCloudsCommand() *cli.Command {
  return &cli.Command{
    Name:  "clouds",
    Usage: "",
    Subcommands: []*cli.Command{
      clouds.New18ComicCommand(),
      clouds.New18PCommand(),
      clouds.NewJ7tuCommand(),
    },
  }
}
