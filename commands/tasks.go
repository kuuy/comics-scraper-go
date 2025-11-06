package commands

import (
  "github.com/urfave/cli/v2"
  "scraper.local/comics/commands/tasks"
)

func NewTasksCommand() *cli.Command {
  return &cli.Command{
    Name:  "tasks",
    Usage: "",
    Subcommands: []*cli.Command{
      tasks.NewScrapersCommand(),
      tasks.NewCloudsCommand(),
    },
  }
}
