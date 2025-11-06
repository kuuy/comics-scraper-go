package comics

import (
  "context"
  "fmt"
  "log"
  "strconv"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  scrapersRepositories "scraper.local/comics/repositories/scrapers/wnacg/comics"
  repositories "scraper.local/comics/repositories/wnacg"
)

type ChaptersHandler struct {
  Db               *gorm.DB
  Rdb              *redis.Client
  Ctx              context.Context
  Nats             *nats.Conn
  Repository       *scrapersRepositories.ChaptersRepository
  ComicsRepository *repositories.ComicsRepository
}

func NewChaptersCommand() *cli.Command {
  var h ChaptersHandler
  return &cli.Command{
    Name:  "chapters",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = ChaptersHandler{
        Db:   common.NewDB(),
        Rdb:  common.NewRedis(),
        Ctx:  context.Background(),
        Nats: common.NewNats(),
      }
      h.Repository = &scrapersRepositories.ChaptersRepository{
        Db: h.Db,
      }
      h.ComicsRepository = &repositories.ComicsRepository{
        Db: h.Db,
      }
      h.Repository.ComicsRepository = h.ComicsRepository
      return nil
    },
    Action: func(c *cli.Context) error {
      if c.Args().Get(0) == "" {
        log.Fatal("source id is empty")
        return nil
      }
      sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
      if err != nil {
        cli.Exit(err.Error(), 1)
      }
      if c.Args().Get(1) == "" {
        log.Fatal("chapter id is empty")
        return nil
      }
      page, err := strconv.ParseInt(c.Args().Get(1), 10, 64)
      if err != nil {
        cli.Exit(err.Error(), 1)
      }
      if err = h.Process(sourceID, page); err != nil {
        return cli.Exit(err.Error(), 1)
      }
      return nil
    },
  }
}

func (h *ChaptersHandler) Process(sourceID int64, chapterID int64) (err error) {
  log.Println(fmt.Sprintf("comics chapters [%v] scrapping...", sourceID))
  comic, err := h.ComicsRepository.Get(sourceID)
  if err != nil {
    return
  }
  photos, err := h.Repository.Process(comic.SourceId, chapterID)
  if err != nil {
    return
  }
  log.Println("comics chapters scraper", photos)
  return
}
