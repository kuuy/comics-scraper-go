package scrapers

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/scrapers/hanime1"
)

func NewHanime1Command() *cli.Command {
  return &cli.Command{
    Name:  "hanime1",
    Usage: "",
    Subcommands: []*cli.Command{
      hanime1.NewComicsCommand(),
      hanime1.NewMediaCommand(),
      hanime1.NewTasksCommand(),
    },
  }
}
