package media

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "encoding/json"
  "log"
  "strconv"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  comicsRepositories "scraper.local/comics/repositories/hanime1"
  repositories "scraper.local/comics/repositories/scrapers/hanime1/tasks/media"
)

type PhotosHandler struct {
  Db               *gorm.DB
  Rdb              *redis.Client
  Ctx              context.Context
  Nats             *nats.Conn
  Repository       *repositories.PhotosRepository
  ComicsRepository *comicsRepositories.ComicsRepository
}

func NewPhotosCommand() *cli.Command {
  var h PhotosHandler
  return &cli.Command{
    Name:  "photos",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = PhotosHandler{
        Db:   common.NewDB(),
        Rdb:  common.NewRedis(),
        Ctx:  context.Background(),
        Nats: common.NewNats(),
      }
      h.Repository = &repositories.PhotosRepository{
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

func (h *PhotosHandler) Apply(limit int) (err error) {
  log.Println("tasks comics photos applying...", limit)
  conditions := map[string]interface{}{
    "status": 2,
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
      for _, photo := range chapter.Photos {
        hash := sha1.Sum([]byte(photo))
        photoSha1 := hex.EncodeToString(hash[:])
        h.Repository.Apply(photo, photoSha1)
      }
    }
  }
  log.Println("tasks media photos apply finished")
  return
}
