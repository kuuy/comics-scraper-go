package commands

import (
  "log"

  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  "scraper.local/comics/models"
)

type DbHandler struct {
  Db *gorm.DB
}

func NewDbCommand() *cli.Command {
  var h DbHandler
  return &cli.Command{
    Name:  "db",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = DbHandler{
        Db: common.NewDB(),
      }
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "migrate",
        Usage: "",
        Action: func(c *cli.Context) error {
          if err := h.migrate(); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *DbHandler) migrate() error {
  log.Println("process migrator")
  h.Db.AutoMigrate(
    &models.Admin{},
  )
  models.New18Comic().AutoMigrate(h.Db)
  models.New18P().AutoMigrate(h.Db)
  models.NewComicBox().AutoMigrate(h.Db)
  models.NewWnacg().AutoMigrate(h.Db)
  models.NewHanime1().AutoMigrate(h.Db)
  models.NewJ7tu().AutoMigrate(h.Db)
  return nil
}
