package comics

import (
  "context"
  "encoding/json"
  "log"
  "strconv"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  repositories "scraper.local/comics/repositories/scrapers/wnacg/tasks/comics"
  comicsRepositories "scraper.local/comics/repositories/wnacg"
)

type ChaptersHandler struct {
  Db               *gorm.DB
  Rdb              *redis.Client
  Ctx              context.Context
  Nats             *nats.Conn
  Repository       *repositories.ChaptersRepository
  ComicsRepository *comicsRepositories.ComicsRepository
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
      h.Repository = &repositories.ChaptersRepository{
        Db: h.Db,
      }
      h.ComicsRepository = &comicsRepositories.ComicsRepository{
        Db: h.Db,
      }
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "apply",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Apply(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *ChaptersHandler) Apply(limit int) (err error) {
  log.Println("tasks comics chapters applying...", limit)
  conditions := map[string]interface{}{
    "status": 1,
  }
  comics := h.ComicsRepository.Ranking(
    []string{
      "source_id",
      "data",
    },
    conditions,
    "add_date",
    1,
    limit,
  )
  for _, comic := range comics {
    var comicData *comicsRepositories.ComicData
    buf, _ := comic.Data.MarshalJSON()
    json.Unmarshal(buf, &comicData)

    for _, chapter := range comicData.Chapters {
      h.Repository.Apply(comic.SourceId, chapter.ID)
    }
  }
  log.Println("tasks comics chapters apply finished")
  return
}
