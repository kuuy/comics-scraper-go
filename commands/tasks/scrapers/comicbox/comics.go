package comicbox

import (
  "context"
  "errors"
  "fmt"
  "log"
  "strconv"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/comics/commands/tasks/scrapers/comicbox/comics"
  "scraper.local/comics/common"
  "scraper.local/comics/config"
  repositories "scraper.local/comics/repositories/comicbox"
  mediaRepositories "scraper.local/comics/repositories/comicbox/media"
  scrapersRepositories "scraper.local/comics/repositories/scrapers/comicbox"
)

type ComicsHandler struct {
  Db                *gorm.DB
  Rdb               *redis.Client
  Ctx               context.Context
  Nats              *nats.Conn
  ComicsRepository  *repositories.ComicsRepository
  PhotosRepository  *mediaRepositories.PhotosRepository
  ScraperRepository *scrapersRepositories.ComicsRepository
}

func NewComicsCommand() *cli.Command {
  var h ComicsHandler
  return &cli.Command{
    Name:  "comics",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = ComicsHandler{
        Db:   common.NewDB(),
        Rdb:  common.NewRedis(),
        Ctx:  context.Background(),
        Nats: common.NewNats(),
      }
      h.ComicsRepository = &repositories.ComicsRepository{
        Db:   h.Db,
        Nats: h.Nats,
      }
      h.PhotosRepository = &mediaRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.ScraperRepository = &scrapersRepositories.ComicsRepository{
        Db: h.Db,
      }
      h.ScraperRepository.ComicsRepository = h.ComicsRepository
      h.ScraperRepository.PhotosRepository = h.PhotosRepository
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "listings",
        Usage: "",
        Action: func(c *cli.Context) error {
          if err := h.Listings(); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "detail",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Detail(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "package",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Package(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "sync",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Sync(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      comics.NewChaptersCommand(),
    },
  }
}

func (h *ComicsHandler) Listings() (err error) {
  log.Println(fmt.Sprintf("tasks scrapers comicbox comics listing..."))
  err = h.ScraperRepository.Listings(1)
  return nil
}

func (h *ComicsHandler) Detail(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers comicbox comics listing [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 0,
  }
  comics := h.ComicsRepository.Ranking(
    []string{"source_id"},
    conditions,
    "update_date",
    1,
    limit,
  )
  for _, comic := range comics {
    err = h.ScraperRepository.Detail(comic.SourceId)
    if err != nil {
      log.Println("err", err)
    }
    log.Println("task", comic.SourceId)
  }
  return
}

func (h *ComicsHandler) Package(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers comicbox comics package [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 3,
  }
  comics := h.ComicsRepository.Ranking(
    []string{
      "id",
      "source_id",
    },
    conditions,
    "update_date",
    1,
    limit,
  )
  for _, comic := range comics {
    comic, err = h.ComicsRepository.Get(comic.SourceId)
    if err != nil {
      continue
    }
    if comic.Status == 5 {
      log.Println("comic has been packaged", comic.SourceId, comic.Status)
      continue
    }
    if comic.Status != 3 {
      log.Println("comic can not package now", comic.SourceId, comic.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_COMICBOX_COMICS_PACKAGE, comic.ID),
    )
    if !mutex.Lock(15 * time.Minute) {
      err = errors.New(fmt.Sprintf("comics package [%v] has been locked...", comic.SourceId))
      continue
    }

    err = h.ScraperRepository.Package(comic)
    if err != nil {
      log.Println("err", err)
    }
    log.Println("comics package finished", comic.SourceId)

    mutex.Unlock()
  }
  return
}

func (h *ComicsHandler) Sync(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers comicbox comics sync [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 5,
  }
  comics := h.ComicsRepository.Ranking(
    []string{
      "id",
      "source_id",
    },
    conditions,
    "update_date",
    1,
    limit,
  )
  for _, comic := range comics {
    comic, err = h.ComicsRepository.Get(comic.SourceId)
    if err != nil {
      continue
    }
    if comic.Status == 6 {
      log.Println("comic has been synced", comic.SourceId, comic.Status)
      return
    }
    if comic.Status != 5 {
      log.Println("comic can not sync now", comic.SourceId, comic.Status)
      return
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_COMICBOX_COMICS_SYNC, comic.ID),
    )
    if !mutex.Lock(15 * time.Minute) {
      err = errors.New(fmt.Sprintf("comics sync [%v] has been locked...", comic.SourceId))
      continue
    }

    err = h.ScraperRepository.Sync(comic)
    if err == nil {
      err = h.ScraperRepository.Clean(comic)
      if err == nil {
        h.ComicsRepository.Updates(comic, map[string]interface{}{
          "status": 6,
        })
      }
    }

    log.Println("comics sync finished", comic.SourceId)

    mutex.Unlock()
  }
  return
}
