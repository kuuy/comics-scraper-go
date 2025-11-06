package _8comic

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "encoding/json"
  "errors"
  "fmt"
  "log"
  "strconv"
  "strings"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/comics/commands/scrapers/18comic/comics"
  "scraper.local/comics/common"
  "scraper.local/comics/config"
  "scraper.local/comics/grpc/services"
  models "scraper.local/comics/models/18comic"
  "scraper.local/comics/repositories"
  comicsRepositories "scraper.local/comics/repositories/18comic"
  mediaRepositories "scraper.local/comics/repositories/18comic/media"
  scrapersRepositories "scraper.local/comics/repositories/scrapers/18comic"
  mediaScrapersRepositories "scraper.local/comics/repositories/scrapers/18comic/media"
  mediaTasksRepositories "scraper.local/comics/repositories/scrapers/18comic/tasks/media"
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
        Db: h.Db,
      }
      h.PhotosRepository = &mediaRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.ScraperRepository = &scrapersRepositories.ComicsRepository{
        Db:  h.Db,
        Rdb: h.Rdb,
        Ctx: h.Ctx,
      }
      h.ScraperRepository.ComicsRepository = h.ComicsRepository
      h.ScraperRepository.PhotosRepository = h.PhotosRepository
      h.ScraperRepository.PhotosTasksRepository = &mediaTasksRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.PhotosScrapersRepository = &mediaScrapersRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.PhotosScrapersRepository.BlobRepository = &repositories.BlobRepository{}
      h.PhotosScrapersRepository.BlobRepository.Service = &services.Blob{
        Ctx: h.Ctx,
      }
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "listings",
        Usage: "",
        Action: func(c *cli.Context) error {
          current := 1
          last := 130
          if c.Args().Get(0) != "" {
            current, _ = strconv.Atoi(c.Args().Get(0))
          }
          if c.Args().Get(1) != "" {
            last, _ = strconv.Atoi(c.Args().Get(1))
          }
          if current < 1 {
            log.Fatal("current is less than 1")
            return nil
          }
          if current > last {
            log.Fatal("current is big than last")
            return nil
          }
          if err := h.Listings(current, last); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "ranking",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("keyword is empty")
            return nil
          }
          keyword := c.Args().Get(0)

          current := 1
          last := 130
          if c.Args().Get(1) != "" {
            current, _ = strconv.Atoi(c.Args().Get(1))
          }
          if c.Args().Get(2) != "" {
            last, _ = strconv.Atoi(c.Args().Get(2))
          }
          if current < 1 {
            log.Fatal("current is less than 1")
            return nil
          }
          if current > last {
            log.Fatal("current is big than last")
            return nil
          }
          if err := h.Ranking(keyword, current, last); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "flush",
        Usage: "",
        Action: func(c *cli.Context) error {
          if err := h.Flush(); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "detail",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Detail(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "download",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Download(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "package",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceId, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Package(sourceId); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "re-package",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceId, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.RePackage(sourceId); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "clean",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceId, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Clean(sourceId); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "sync",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceId, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Sync(sourceId); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      comics.NewChaptersCommand(),
    },
  }
}

func (h *ComicsHandler) Listings(current int, last int) (err error) {
  log.Println(fmt.Sprintf("comics listings [%d] [%d] scrapping...", current, last))
  for i := current; i <= last; i++ {
    err = h.ScraperRepository.Listings(i)
    if err != nil {
      return
    }
    log.Println("comics listings scraper", i)
  }
  return
}

func (h *ComicsHandler) Ranking(keyword string, current int, last int) (err error) {
  log.Println(fmt.Sprintf("comics ranking [%v] [%d] [%d] scrapping...", keyword, current, last))
  for i := current; i <= last; i++ {
    err = h.ScraperRepository.Ranking(keyword, i)
    if err != nil {
      return
    }
    log.Println("comics ranking scraper", i)
  }
  return
}

func (h *ComicsHandler) Flush() (err error) {
  log.Println("comics flush")
  items, _ := h.Rdb.SMembers(h.Ctx, config.REDIS_KEY_SCRAPRES_18COMIC_RANKING).Result()

  var comic *models.Comic
  for _, item := range items {
    sourceId, _ := strconv.ParseInt(item, 10, 64)
    comic, err = h.ComicsRepository.Get(sourceId)
    if err != nil {
      continue
    }
    if comic.Status == 1 {
      log.Println("comic can not flush detail now", comic.SourceId, comic.Status)
      h.Rdb.SRem(h.Ctx, config.REDIS_KEY_SCRAPRES_18COMIC_RANKING, item)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18COMIC_COMICS_DETAIL, comic.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comics detail [%v] has been locked...", comic))
      continue
    }

    err = h.Detail(sourceId)
    if err == nil {
      h.Rdb.SRem(h.Ctx, config.REDIS_KEY_SCRAPRES_18COMIC_RANKING, item)
    }

    mutex.Unlock()
  }
  return
}

func (h *ComicsHandler) Detail(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("comics detail [%v] scrapping...", sourceID))
  err = h.ScraperRepository.Detail(sourceID)
  log.Println("comics detail scraper")
  return
}

func (h *ComicsHandler) Download(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("comics download [%v] scrapping...", sourceID))
  comic, err := h.ComicsRepository.Get(sourceID)
  if err != nil {
    return
  }
  if comic.Status != 2 {
    log.Println("comic can not download now", comic.SourceId, comic.Status)
    return
  }

  mutex := common.NewMutex(
    h.Rdb,
    h.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18COMIC_COMICS_DOWNLOAD, comic.ID),
  )
  if !mutex.Lock(3 * time.Hour) {
    err = errors.New(fmt.Sprintf("comics download [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  isScrapped := true

  hash := sha1.Sum([]byte(comic.Cover))
  urlSha1 := hex.EncodeToString(hash[:])
  if !h.PhotosRepository.IsExists(comic.Cover, urlSha1) {
    err = h.PhotosScrapersRepository.Download(comic.Cover, urlSha1)
    if err != nil {
      log.Println("err", err)
      isScrapped = false
    }
  }

  var comicData *comicsRepositories.ComicData
  buf, _ := comic.Data.MarshalJSON()
  json.Unmarshal(buf, &comicData)

  for _, chapter := range comicData.Chapters {
    photos := h.ComicsRepository.ChapterPhotos(comic.SourceId, chapter.ID, 2)
    for _, photo := range photos {
      isNotFound := false
      if photo.Url == "" || strings.HasPrefix(photo.Url, "https://data/") {
        chapter.Count--
        h.ComicsRepository.Updates(comic, map[string]interface{}{
          "data": common.JSONMap(comicData),
        })
        h.ComicsRepository.RemovePhoto(photo)
        continue
      }
      hash = sha1.Sum([]byte(photo.Url))
      urlSha1 = hex.EncodeToString(hash[:])
      if !h.PhotosRepository.IsExists(photo.Url, urlSha1) {
        if comic.SourceId < 220980 {
          log.Println("download", photo.Url)
          err = h.PhotosScrapersRepository.Download(photo.Url, urlSha1)
        } else {
          log.Println("decode", photo.Url)
          err = h.PhotosScrapersRepository.Decode(photo.Url, urlSha1)
        }
        if err != nil {
          if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
            isNotFound = true
          } else {
            log.Println("photo download err", photo.Url, err)
            isScrapped = false
          }
        }
        if isNotFound {
          log.Println("photo not exists", err)
          chapter.Count--
          h.ComicsRepository.Updates(comic, map[string]interface{}{
            "data": common.JSONMap(comicData),
          })
          h.ComicsRepository.RemovePhoto(photo)
        }
      }
    }
    log.Println("task", comic.SourceId, chapter.ID)
  }

  if isScrapped {
    h.ComicsRepository.Updates(comic, map[string]interface{}{
      "status": 3,
    })
  }

  log.Println("comics download finished", comic.SourceId, isScrapped)
  return
}

func (h *ComicsHandler) Package(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("comics package [%v] scrapping...", sourceID))

  comic, err := h.ComicsRepository.Get(sourceID)
  if err != nil {
    return
  }
  if comic.Status == 5 {
    log.Println("comic has been packaged", comic.SourceId, comic.Status)
    return
  }
  if comic.Status != 3 {
    log.Println("comic can not package now", comic.SourceId, comic.Status)
    return
  }

  mutex := common.NewMutex(
    h.Rdb,
    h.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18COMIC_COMICS_PACKAGE, comic.ID),
  )
  if !mutex.Lock(15 * time.Minute) {
    err = errors.New(fmt.Sprintf("comics package [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  err = h.ScraperRepository.Package(comic)

  log.Println("comics package finished", comic.SourceId)
  return
}

func (h *ComicsHandler) RePackage(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("comics re package [%v] scrapping...", sourceID))

  comic, err := h.ComicsRepository.Get(sourceID)
  if err != nil {
    return
  }

  mutex := common.NewMutex(
    h.Rdb,
    h.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18COMIC_COMICS_PACKAGE, comic.ID),
  )
  if !mutex.Lock(15 * time.Minute) {
    err = errors.New(fmt.Sprintf("comics package [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  h.Rdb.SRem(h.Ctx, config.REDIS_KEY_SCRAPRES_18COMIC_PACKAGE, comic.SourceId)

  err = h.ScraperRepository.RePackage(comic)

  log.Println("comics package finished", comic.SourceId)
  return
}

func (h *ComicsHandler) Clean(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("comics package [%v] scrapping...", sourceID))

  comic, err := h.ComicsRepository.Get(sourceID)
  if err != nil {
    return
  }

  mutex := common.NewMutex(
    h.Rdb,
    h.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18COMIC_COMICS_CLEAN, comic.ID),
  )
  if !mutex.Lock(15 * time.Minute) {
    err = errors.New(fmt.Sprintf("comics clean [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  err = h.ScraperRepository.Clean(comic)

  log.Println("comics clean finished", comic.SourceId)
  return
}

func (h *ComicsHandler) Sync(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("comics sync [%v] scrapping...", sourceID))

  comic, err := h.ComicsRepository.Get(sourceID)
  if err != nil {
    return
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
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18COMIC_COMICS_SYNC, comic.ID),
  )
  if !mutex.Lock(15 * time.Minute) {
    err = errors.New(fmt.Sprintf("comics clean [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  err = h.ScraperRepository.Sync(comic)
  if err == nil {
    h.ComicsRepository.Updates(comic, map[string]interface{}{
      "status": 6,
    })
  }

  log.Println("comics sync finished", comic.SourceId)
  return
}
