package _8p

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "encoding/json"
  "errors"
  "fmt"
  "io"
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

  "scraper.local/comics/commands/tasks/scrapers/18p/comics"
  "scraper.local/comics/common"
  "scraper.local/comics/config"
  models "scraper.local/comics/models/18p"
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
        Db:  h.Db,
        Rdb: h.Rdb,
        Ctx: h.Ctx,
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
        Name:  "pages",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Pages(limit); err != nil {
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
        Name:  "clean",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Clean(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "fix",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Fix(limit); err != nil {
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
      {
        Name:  "recover",
        Usage: "",
        Action: func(c *cli.Context) error {
          if err := h.Recover(); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "scan",
        Usage: "",
        Action: func(c *cli.Context) error {
          if err := h.Scan(); err != nil {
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
  log.Println(fmt.Sprintf("tasks scrapers 18p comics listing..."))
  err = h.ScraperRepository.Listings(1)
  return nil
}

func (h *ComicsHandler) Detail(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 18p comics detail [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 0,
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
    if comic.Status != 0 {
      log.Println("comic can not scraper detail now", comic.SourceId, comic.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18P_COMICS_DETAIL, comic.ID),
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

func (h *ComicsHandler) Pages(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 18p comics pages [%v]...", limit))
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
      log.Println("comic can not scraper chapters now", comic.SourceId, comic.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18P_COMICS_PAGES, comic.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comics clean [%v] has been locked...", comic.SourceId))
      continue
    }

    for i := 2; i <= comic.Chapters/28; i++ {
      err = h.ScraperRepository.Pages(comic)
      if err != nil {
        log.Println("err", err)
        break
      }
    }
    log.Println("task", comic.SourceId)

    mutex.Unlock()
  }
  return
}

func (h *ComicsHandler) Download(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 18p comics download [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 2,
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
    if comic.Status != 2 {
      log.Println("comic can not download now", comic.SourceId, comic.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18P_COMICS_DOWNLOAD, comic.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comics clean [%v] has been locked...", comic.SourceId))
      continue
    }

    isNotFound := false
    isScrapped := true

    if comic.Cover != "" {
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
    }

    var comicData *comicsRepositories.ComicData
    buf, _ := comic.Data.MarshalJSON()
    json.Unmarshal(buf, &comicData)

    for _, chapter := range comicData.Chapters {
      var photos []string
      for _, url := range chapter.Photos {
        if url == "" || strings.HasSuffix(url, "18pfun.com") || strings.HasPrefix(url, "/") || strings.Contains(url, "[") {
          isNotFound = true
          continue
        }
        hash := sha1.Sum([]byte(url))
        urlSha1 := hex.EncodeToString(hash[:])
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
  log.Println(fmt.Sprintf("tasks scrapers 18p comics package [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 3,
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
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18P_COMICS_PACKAGE, comic.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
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

func (h *ComicsHandler) Clean(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 18p comics clean [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 2,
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

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18P_COMICS_CLEAN, comic.ID),
    )
    if !mutex.Lock(15 * time.Minute) {
      err = errors.New(fmt.Sprintf("comics clean [%v] has been locked...", comic.SourceId))
      continue
    }

    err = h.ScraperRepository.Clean(comic)
    log.Println("comics clean finished", comic.SourceId)

    mutex.Unlock()
  }
  return
}

func (h *ComicsHandler) Fix(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 18p comics fix [%v]...", limit))
  conditions := map[string]interface{}{
    "status": []int{1, 2, 12, 3, 5, 6},
  }
  comics := h.ComicsRepository.Ranking(
    []string{
      "id",
      "source_id",
      "cover",
    },
    conditions,
    "update_date",
    1,
    limit,
  )
  for _, comic := range comics {
    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18P_COMICS_FIX, comic.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comics fix [%v] has been locked...", comic.SourceId))
      continue
    }

    h.ComicsRepository.SavePhoto(comic.SourceId, 0, 0, comic.Cover)
    //err = h.ScraperRepository.Detail(comic.SourceId)
    //if err != nil {
    //  log.Println("err", err)
    //  mutex.Unlock()
    //  continue
    //}
    //
    //comic, _ = h.ComicsRepository.Get(comic.SourceId)
    //
    //ok := true
    //for i := 2; i <= comic.Chapters/28; i++ {
    //  err = h.ScraperRepository.Pages(comic)
    //  if err != nil {
    //    log.Println("err", err)
    //    ok = false
    //    break
    //  }
    //}
    //if !ok {
    //  mutex.Unlock()
    //  continue
    //}
    //
    //comic, _ = h.ComicsRepository.Get(comic.SourceId)
    //
    //err = h.ScraperRepository.Fix(comic)
    //if err != nil {
    //  log.Println("err", err)
    //  mutex.Unlock()
    //  continue
    //}
    //
    //h.ComicsRepository.Update(comic, "status", 6)

    log.Println("comics fix finished", comic.SourceId)
    mutex.Unlock()
  }
  return
}

func (h *ComicsHandler) Sync(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 18p comics sync [%v]...", limit))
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
      continue
    }
    if comic.Status != 5 {
      log.Println("comic can not sync now", comic.SourceId, comic.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18P_COMICS_SYNC, comic.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comics sync [%v] has been locked...", comic.SourceId))
      continue
    }

    err = h.ScraperRepository.Sync(comic)
    if err == nil {
      h.ComicsRepository.Update(comic, "status", 6)
    }

    log.Println("comics sync finished", comic.SourceId)

    mutex.Unlock()
  }
  return
}

func (h *ComicsHandler) Recover() (err error) {
  dst := path.Join(common.GetEnvString("S3FS_STORAGE_PATH"), "18p")
  if _, err = os.Stat(dst); err != nil {
    return
  }

  entries, err := os.ReadDir(dst)
  if err != nil {
    log.Fatal(err)
  }

  var sourceId int64
  var chapterId int64
  var comic *models.Comic
  var subDst string
  var coverDst string
  var subEntries []os.DirEntry
  var coverEntries []os.DirEntry

  for _, f := range entries {
    if f.IsDir() {
      sourceId, err = strconv.ParseInt(f.Name(), 10, 64)
      if err != nil {
        continue
      }
      comic, err = h.ComicsRepository.Get(sourceId)
      if err != nil {
        continue
      }
      var comicData *comicsRepositories.ComicData
      buf, _ := comic.Data.MarshalJSON()
      json.Unmarshal(buf, &comicData)

      subDst = path.Join(dst, f.Name())
      subEntries, err = os.ReadDir(subDst)
      if err != nil {
        continue
      }
      for _, g := range subEntries {
        if g.IsDir() {
          chapterId, err = strconv.ParseInt(g.Name(), 10, 64)
          if err != nil {
            continue
          }
          for i, chapter := range comicData.Chapters {
            if chapter.ID == chapterId {
              canRemove := true
              coverDst = path.Join(subDst, fmt.Sprintf("%v", i+1))
              err = os.MkdirAll(coverDst, os.ModePerm)
              if err != nil {
                break
              }
              log.Println("dir cover", chapterId, path.Join(subDst, g.Name()), coverDst)
              coverEntries, err = os.ReadDir(path.Join(subDst, g.Name()))
              if err != nil {
                log.Println("cover error", err.Error())
                break
              }
              for _, h := range coverEntries {
                if h.IsDir() {
                  continue
                }
                log.Println("file cover", path.Join(subDst, g.Name(), h.Name()), path.Join(coverDst, h.Name()))
                err = common.Copy(path.Join(subDst, g.Name(), h.Name()), path.Join(coverDst, h.Name()))
                if err == nil {
                  log.Println("file cover finished", path.Join(subDst, h.Name()), path.Join(coverDst, h.Name()))
                  os.Remove(path.Join(subDst, g.Name(), h.Name()))
                } else {
                  canRemove = false
                }
              }
              if canRemove {
                log.Println("remove sub dst", path.Join(subDst, g.Name()))
                os.Remove(path.Join(subDst, g.Name()))
              }
              break
            }
          }
        }
      }

      log.Println("comic found", comic.SourceId)
      continue
    }

    if err == nil {
      log.Println("file recover finished", dst)
      //os.Remove(path.Join(src, f.Name()))
    }
  }

  return err
}

func (h *ComicsHandler) Scan() (err error) {
  dst := path.Join(common.GetEnvString("S3FS_STORAGE_PATH"), "18p")
  if _, err = os.Stat(dst); err != nil {
    return
  }

  entries, err := os.ReadDir(dst)
  if err != nil {
    log.Fatal(err)
  }

  var sourceId int64
  var chapterId int64
  var comic *models.Comic
  var subDst string
  var coverDst string
  var subEntries []os.DirEntry
  var coverEntries []os.DirEntry

  for _, f := range entries {
    if f.IsDir() {
      sourceId, err = strconv.ParseInt(f.Name(), 10, 64)
      if err != nil {
        continue
      }
      comic, err = h.ComicsRepository.Get(sourceId)
      if err != nil {
        continue
      }
      var comicData *comicsRepositories.ComicData
      buf, _ := comic.Data.MarshalJSON()
      json.Unmarshal(buf, &comicData)

      subDst = path.Join(dst, f.Name())
      subEntries, err = os.ReadDir(subDst)
      if err != nil {
        continue
      }
      for _, g := range subEntries {
        if g.IsDir() {
          chapterId, err = strconv.ParseInt(g.Name(), 10, 64)
          if err != nil {
            continue
          }
          for i, chapter := range comicData.Chapters {
            if chapter.ID == chapterId {
              canRemove := true
              coverDst = path.Join(subDst, fmt.Sprintf("%v", i+1))
              err = os.MkdirAll(coverDst, os.ModePerm)
              if err != nil {
                break
              }
              log.Println("dir cover", chapterId, path.Join(subDst, g.Name()), coverDst)
              coverEntries, err = os.ReadDir(path.Join(subDst, g.Name()))
              if err != nil {
                log.Println("cover error", err.Error())
                break
              }
              for _, h := range coverEntries {
                if h.IsDir() {
                  continue
                }
                log.Println("file cover", path.Join(subDst, g.Name(), h.Name()), path.Join(coverDst, h.Name()))
                err = common.Copy(path.Join(subDst, g.Name(), h.Name()), path.Join(coverDst, h.Name()))
                if err == nil {
                  log.Println("file cover finished", path.Join(subDst, h.Name()), path.Join(coverDst, h.Name()))
                  os.Remove(path.Join(subDst, g.Name(), h.Name()))
                } else {
                  canRemove = false
                }
              }
              if canRemove {
                log.Println("remove sub dst", path.Join(subDst, g.Name()))
                os.Remove(path.Join(subDst, g.Name()))
              }
              break
            }
          }
        }
      }

      log.Println("comic found", comic.SourceId)
      continue
    }

    if err == nil {
      log.Println("file recover finished", dst)
      //os.Remove(path.Join(src, f.Name()))
    }
  }

  return err
}
