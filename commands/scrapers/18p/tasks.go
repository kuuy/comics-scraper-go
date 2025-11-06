package _8p

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/scrapers/18p/tasks"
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
