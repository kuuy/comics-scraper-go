package hanime1

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/scrapers/hanime1/tasks"
)

func NewTasksCommand() *cli.Command {
  return &cli.Command{
    Name:  "tasks",
    Usage: "",
    Subcommands: []*cli.Command{
      tasks.NewMediaCommand(),
    },
  }
}
