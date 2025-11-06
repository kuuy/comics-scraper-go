package wnacg

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/scrapers/wnacg/tasks"
)

func NewTasksCommand() *cli.Command {
  return &cli.Command{
    Name:  "tasks",
    Usage: "",
    Subcommands: []*cli.Command{
      tasks.NewComicsCommand(),
      tasks.NewMediaCommand(),
    },
  }
}
