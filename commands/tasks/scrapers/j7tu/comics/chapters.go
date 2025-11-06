package comics

import (
  "context"
  "encoding/json"
  "fmt"
  "log"
  "strconv"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  "scraper.local/comics/config"
  repositories "scraper.local/comics/repositories/j7tu"
  scrapersRepositories "scraper.local/comics/repositories/scrapers/j7tu/comics"
)

type ChaptersHandler struct {
  Db                *gorm.DB
  Rdb               *redis.Client
  Ctx               context.Context
  Nats              *nats.Conn
  ComicsRepository  *repositories.ComicsRepository
  ScraperRepository *scrapersRepositories.ChaptersRepository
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
      h.ComicsRepository = &repositories.ComicsRepository{
        Db: h.Db,
      }
      h.ScraperRepository = &scrapersRepositories.ChaptersRepository{
        Db: h.Db,
      }
      h.ScraperRepository.ComicsRepository = h.ComicsRepository
      return nil
    },
    Action: func(c *cli.Context) error {
      limit, _ := strconv.Atoi(c.Args().Get(0))
      if limit < 20 {
        limit = 20
      }
      if err := h.Process(limit); err != nil {
        return cli.Exit(err.Error(), 1)
      }
      return nil
    },
  }
}

func (h *ChaptersHandler) Process(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers j7tu comics chapters scrapping [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 1,
  }
  comics := h.ComicsRepository.Ranking(
    []string{"id"},
    conditions,
    "",
    1,
    limit,
  )
  for _, comic := range comics {
    comic, err = h.ComicsRepository.Find(comic.ID)
    if err != nil {
      continue
    }
    if comic.Status != 1 {
      log.Println("comic chapter can not scraper now", comic.SourceId, comic.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18P_COMICS_CHAPTERS_PROCESS, comic.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      continue
    }

    var comicData *repositories.ComicData
    buf, _ := comic.Data.MarshalJSON()
    json.Unmarshal(buf, &comicData)

    if len(comicData.Chapters) == 0 {
      h.ComicsRepository.Update(comic, "status", 4)
      mutex.Unlock()
      continue
    }

    isScrapped := true
    for _, chapter := range comicData.Chapters {
      if chapter.PhotosCount > 0 {
        continue
      }
      isScrapped = false
      err = h.ScraperRepository.Process(comic, chapter.ID)
      if err != nil {
        log.Println("err", err)
      }
      log.Println("task", comic.SourceId, chapter.ID)
    }

    if isScrapped {
      h.ComicsRepository.Update(comic, "status", 2)
    }

    mutex.Unlock()
  }

  return
}
