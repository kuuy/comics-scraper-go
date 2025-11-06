package wnacg

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "encoding/json"
  "errors"
  "fmt"
  "io"
  "log"
  "strconv"
  "strings"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/comics/commands/tasks/scrapers/wnacg/comics"
  "scraper.local/comics/common"
  "scraper.local/comics/config"
  scrapersRepositories "scraper.local/comics/repositories/scrapers/wnacg"
  mediaScrapersRepositories "scraper.local/comics/repositories/scrapers/wnacg/media"
  comicsRepositories "scraper.local/comics/repositories/wnacg"
  mediaRepositories "scraper.local/comics/repositories/wnacg/media"
)

type ComicsHandler struct {
  Db                       *gorm.DB
  Rdb                      *redis.Client
  Ctx                      context.Context
  Nats                     *nats.Conn
  ComicsRepository         *comicsRepositories.ComicsRepository
  PhotosRepository         *mediaRepositories.PhotosRepository
  ScraperRepository        *scrapersRepositories.ComicsRepository
  PhotosScrapersRepository *mediaScrapersRepositories.PhotosRepository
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
      h.ComicsRepository = &comicsRepositories.ComicsRepository{
        Db:   h.Db,
        Nats: h.Nats,
      }
      h.PhotosRepository = &mediaRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.ScraperRepository = &scrapersRepositories.ComicsRepository{
        Db: h.Db,
      }
      h.PhotosScrapersRepository = &mediaScrapersRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.ScraperRepository.ComicsRepository = h.ComicsRepository
      h.ScraperRepository.PhotosRepository = h.PhotosRepository
      h.ScraperRepository.PhotosScrapersRepository = h.PhotosScrapersRepository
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
        Name:  "download",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Download(limit); err != nil {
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
  log.Println(fmt.Sprintf("tasks scrapers wnacg comics listing..."))
  err = h.ScraperRepository.Listings(1)
  return nil
}

func (h *ComicsHandler) Detail(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers wnacg comics listing [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 0,
  }
  comics := h.ComicsRepository.Ranking(
    []string{"source_id"},
    conditions,
    "add_date",
    1,
    limit,
  )
  for _, comic := range comics {
    comic, err = h.ComicsRepository.Get(comic.SourceId)
    if err != nil {
      continue
    }
    if comic.Status != 0 {
      log.Println("comic can not scraper detail now", comic.SourceId, comic.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_WNACG_COMICS_DETAIL, comic.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comics clean [%v] has been locked...", comic.SourceId))
      continue
    }

    err = h.ScraperRepository.Detail(comic.SourceId)
    if err != nil {
      log.Println("err", err)
    }
    log.Println("task", comic.SourceId)

    mutex.Unlock()
  }
  return
}

func (h *ComicsHandler) Download(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers wnacg comics download [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 2,
  }
  comics := h.ComicsRepository.Ranking(
    []string{
      "id",
      "source_id",
    },
    conditions,
    "add_date",
    1,
    limit,
  )
  for _, comic := range comics {
    comic, err = h.ComicsRepository.Get(comic.SourceId)
    if err != nil {
      continue
    }
    if comic.Status != 2 {
      log.Println("comic can not download now", comic.SourceId, comic.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_WNACG_COMICS_DOWNLOAD, comic.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comics clean [%v] has been locked...", comic.SourceId))
      continue
    }

    isNotFound := false
    isScrapped := true

    hash := sha1.Sum([]byte(comic.Cover))
    urlSha1 := hex.EncodeToString(hash[:])
    if !h.PhotosRepository.IsExists(comic.Cover, urlSha1) {
      err = h.PhotosScrapersRepository.Download(comic.Cover, urlSha1)
      if err != nil {
        if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
          h.ComicsRepository.Update(comic, "status", 10)
          return err
        } else if strings.HasSuffix(err.Error(), "unknow filetype") {
          h.ComicsRepository.Update(comic, "status", 10)
          return err
        } else if errors.Is(err, io.EOF) {
          h.ComicsRepository.Update(comic, "status", 10)
          return err
        } else {
          log.Println("cover download err", comic.Cover, err)
          isScrapped = false
        }
      }
    }

    var comicData *comicsRepositories.ComicData
    buf, _ := comic.Data.MarshalJSON()
    json.Unmarshal(buf, &comicData)

    for _, chapter := range comicData.Chapters {
      var photos []string
      for _, url := range chapter.Photos {
        if url == "" || strings.HasPrefix(url, "https://data/") {
          isNotFound = true
          continue
        }
        hash = sha1.Sum([]byte(url))
        urlSha1 = hex.EncodeToString(hash[:])
        if !h.PhotosRepository.IsExists(url, urlSha1) {
          err = h.PhotosScrapersRepository.Download(url, urlSha1)
          if err != nil {
            if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
              isNotFound = true
            } else if strings.HasSuffix(err.Error(), "unknow filetype") {
              isNotFound = true
            } else if errors.Is(err, io.EOF) {
              isNotFound = true
            } else {
              log.Println("photo download err", url, err)
              isScrapped = false
            }
          } else {
            photos = append(photos, url)
          }
        } else {
          photos = append(photos, url)
        }
      }
      chapter.Photos = photos
      log.Println("task", comic.SourceId, chapter.ID)
    }

    if isNotFound {
      h.ComicsRepository.Updates(comic, map[string]interface{}{
        "data": common.JSONMap(comicData),
      })
    }

    if isScrapped {
      h.ComicsRepository.Updates(comic, map[string]interface{}{
        "status": 3,
      })
    }

    log.Println("comics download finished", comic.SourceId, isScrapped, isNotFound)

    mutex.Unlock()
  }
  return
}

func (h *ComicsHandler) Package(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers wnacg comics package [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 3,
  }
  comics := h.ComicsRepository.Ranking(
    []string{
      "id",
      "source_id",
    },
    conditions,
    "add_date",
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
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_WNACG_COMICS_PACKAGE, comic.ID),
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
  log.Println(fmt.Sprintf("tasks scrapers wnacg comics sync [%v]...", limit))

  conditions := map[string]interface{}{
    "status": 5,
  }
  comics := h.ComicsRepository.Ranking(
    []string{
      "id",
      "source_id",
    },
    conditions,
    "add_date",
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
      continue
    }
    if comic.Status != 5 {
      log.Println("comic can not sync now", comic.SourceId, comic.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_WNACG_COMICS_SYNC, comic.ID),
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
    if err != nil {
      log.Println("comic sync failed", comic.SourceId, err.Error())
    }

    log.Println("comics sync finished", comic.SourceId)

    mutex.Unlock()
  }

  return
}
