package _8comic

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/scrapers/18comic/tasks"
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
