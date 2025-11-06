package _8p

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "encoding/json"
  "errors"
  "fmt"
  "log"
  "os"
  "path"
  "strconv"
  "strings"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/comics/commands/scrapers/18p/comics"
  "scraper.local/comics/common"
  "scraper.local/comics/config"
  comicsRepositories "scraper.local/comics/repositories/18p"
  mediaRepositories "scraper.local/comics/repositories/18p/media"
  scrapersRepositories "scraper.local/comics/repositories/scrapers/18p"
  mediaScrapersRepositories "scraper.local/comics/repositories/scrapers/18p/media"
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
        Name:  "pages",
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
          if err = h.Pages(sourceID); err != nil {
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
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Package(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "fix",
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
          if err = h.Fix(sourceID); err != nil {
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
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Clean(sourceID); err != nil {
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
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Sync(sourceID); err != nil {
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

func (h *ComicsHandler) Detail(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("comics detail [%v] scrapping...", sourceID))
  err = h.ScraperRepository.Detail(sourceID)
  log.Println("comics detail scraper")
  return
}

func (h *ComicsHandler) Pages(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("comics chapters [%v] scrapping...", sourceID))

  comic, err := h.ComicsRepository.Get(sourceID)
  if err != nil {
    return
  }
  if comic.Status != 1 {
    log.Println("comic chapters can not scrapping now", comic.SourceId, comic.Status)
    return
  }

  mutex := common.NewMutex(
    h.Rdb,
    h.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18P_COMICS_PAGES, comic.ID),
  )
  if !mutex.Lock(15 * time.Minute) {
    err = errors.New(fmt.Sprintf("comics chapters [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  err = h.ScraperRepository.Pages(comic)

  log.Println("comics pages finished", comic.SourceId)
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
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18P_MEDIA_PHOTOS_PROCESS, comic.ID),
  )
  if !mutex.Lock(3 * time.Hour) {
    err = errors.New(fmt.Sprintf("comics download [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  isNotFound := false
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
    var photos []string
    for _, url := range chapter.Photos {
      hash = sha1.Sum([]byte(url))
      urlSha1 = hex.EncodeToString(hash[:])
      if !h.PhotosRepository.IsExists(url, urlSha1) {
        err = h.PhotosScrapersRepository.Download(url, urlSha1)
        if err != nil {
          if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
            isNotFound = true
          } else if strings.HasSuffix(err.Error(), "unknow filetype") {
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
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18P_COMICS_PACKAGE, comic.ID),
  )
  if !mutex.Lock(3 * time.Hour) {
    err = errors.New(fmt.Sprintf("comics package [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  err = h.ScraperRepository.Package(comic)

  log.Println("comics package finished", comic.SourceId)
  return
}

func (h *ComicsHandler) Fix(sourceID int64) (err error) {
  comic, err := h.ComicsRepository.Get(sourceID)
  if err != nil {
    return
  }

  src := path.Join(common.GetEnvString("SCRAPER_STORAGE_PATH"), "18p", fmt.Sprintf("%v", comic.SourceId))
  if _, err = os.Stat(src); err == nil {
    return
  }

  dst := path.Join(common.GetEnvString("S3FS_STORAGE_PATH"), "18p", fmt.Sprintf("%v", comic.SourceId))
  if _, err = os.Stat(dst); err != nil {
    return
  }
  err = os.RemoveAll(src)
  if err == nil {
    err = os.Symlink(dst, src)
  }
  h.ComicsRepository.Update(comic, "status", 6)
  log.Println("comics fix finished", comic.SourceId)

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
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18P_COMICS_CLEAN, comic.ID),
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
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18P_COMICS_SYNC, comic.ID),
  )
  if !mutex.Lock(3 * time.Hour) {
    err = errors.New(fmt.Sprintf("comics clean [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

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
  return
}
