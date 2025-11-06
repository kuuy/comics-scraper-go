package j7tu

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "encoding/json"
  "errors"
  "fmt"
  "hash/crc32"
  "io"
  "log"
  "os"
  "path"
  "scraper.local/comics/grpc/services"
  "scraper.local/comics/repositories"
  "strconv"
  "strings"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/comics/commands/tasks/scrapers/j7tu/comics"
  "scraper.local/comics/common"
  "scraper.local/comics/config"
  models "scraper.local/comics/models/j7tu"
  comicsRepositories "scraper.local/comics/repositories/j7tu"
  mediaRepositories "scraper.local/comics/repositories/j7tu/media"
  scrapersRepositories "scraper.local/comics/repositories/scrapers/j7tu"
  mediaScrapersRepositories "scraper.local/comics/repositories/scrapers/j7tu/media"
)

type ComicsHandler struct {
  Db                      *gorm.DB
  Rdb                     *redis.Client
  Ctx                     context.Context
  Nats                    *nats.Conn
  ComicsRepository        *comicsRepositories.ComicsRepository
  PhotosRepository        *mediaRepositories.PhotosRepository
  ScraperRepository       *scrapersRepositories.ComicsRepository
  PhotosScraperRepository *mediaScrapersRepositories.PhotosRepository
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
      h.PhotosScraperRepository = &mediaScrapersRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.PhotosScraperRepository.BlobRepository = &repositories.BlobRepository{}
      h.PhotosScraperRepository.BlobRepository.Service = &services.Blob{
        Ctx: h.Ctx,
      }
      h.ScraperRepository.ComicsRepository = h.ComicsRepository
      h.ScraperRepository.PhotosRepository = h.PhotosRepository
      h.ScraperRepository.PhotosScraperRepository = h.PhotosScraperRepository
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
        Name:  "re-package",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.RePackage(limit); err != nil {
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
        Name:  "check",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Check(limit); err != nil {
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
  log.Println(fmt.Sprintf("tasks scrapers j7tu comics listing..."))
  err = h.ScraperRepository.Listings(1)
  return nil
}

func (h *ComicsHandler) Detail(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers j7tu comics detail [%v]...", limit))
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
  log.Println(fmt.Sprintf("tasks scrapers j7tu comics pages [%v]...", limit))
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
  log.Println(fmt.Sprintf("tasks scrapers j7tu comics download [%v]...", limit))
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
        err = h.PhotosScraperRepository.Download(comic.Cover, urlSha1)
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
      photos := h.ComicsRepository.ChapterPhotos(comic.SourceId, chapter.ID)
      for _, photo := range photos {
        hash := sha1.Sum([]byte(photo.Url))
        urlSha1 := hex.EncodeToString(hash[:])
        if !h.PhotosRepository.IsExists(photo.Url, urlSha1) {
          err = h.PhotosScraperRepository.Download(photo.Url, urlSha1)
          if err != nil {
            if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
              isNotFound = true
            } else if strings.HasSuffix(err.Error(), "unknow filetype") {
              isNotFound = true
            } else if errors.Is(err, io.EOF) {
              isNotFound = true
            } else {
              log.Println("photo download err", err)
              isScrapped = false
            }
          }
          if isNotFound {
            log.Println("photo not exists", err)
            h.ComicsRepository.RemovePhoto(photo)
          }
        }
        log.Println("task", comic.SourceId, chapter.ID)
      }

      if isScrapped {
        h.ComicsRepository.Updates(comic, map[string]interface{}{
          "status": 3,
        })
      }

      log.Println("task", comic.SourceId, chapter.ID)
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
  log.Println(fmt.Sprintf("tasks scrapers j7tu comics package [%v]...", limit))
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
  log.Println(fmt.Sprintf("tasks scrapers j7tu comics clean [%v]...", limit))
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

func (h *ComicsHandler) Check(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers j7tu comics check [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 6,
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
    if comic.Status != 6 {
      log.Println("comic can not check now", comic.SourceId, comic.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18P_COMICS_CHECK, comic.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comics sync [%v] has been locked...", comic.SourceId))
      continue
    }

    err = h.ScraperRepository.Check(comic)
    if err == nil {
      log.Println("comics check failed", comic.SourceId, err)
    }

    log.Println("comics check finished", comic.SourceId)

    mutex.Unlock()
  }
  return
}

func (h *ComicsHandler) Fix(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers j7tu comics fix [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 22,
  }
  comics := h.ComicsRepository.Ranking(
    []string{"id"},
    conditions,
    "update_date",
    1,
    limit,
  )
  for _, comic := range comics {
    comic, err = h.ComicsRepository.Find(comic.ID)
    if err != nil {
      continue
    }
    if comic.Status != 22 {
      log.Println("comic can not fix now", comic.SourceId, comic.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18P_COMICS_FIX, comic.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comics fix [%v] has been locked...", comic.SourceId))
      continue
    }

    crc32q := crc32.MakeTable(0xD5828281)

    dst := path.Join(
      common.GetEnvString("S3FS_STORAGE_PATH"),
      "j7tu",
      fmt.Sprintf("%v", comic.SourceId),
    )

    var dstPath string

    if comic.Cover != "" {
      hash := sha1.Sum([]byte(comic.Cover))
      urlSha1 := hex.EncodeToString(hash[:])
      if h.PhotosRepository.IsExists(comic.Cover, urlSha1) {
        for {
          photo, err := h.PhotosRepository.Get(comic.Cover, urlSha1)
          if err != nil {
            log.Println("cover not exists", err)
            break
          }

          dstPath = path.Join(dst, fmt.Sprintf("cover.%s", photo.Extension))
          log.Println("dstPath", dstPath)

          c := crc32.Checksum([]byte(photo.Filehash), crc32q)
          src := fmt.Sprintf(
            "%s/photos/%d/%d/%s.%s",
            common.GetEnvString("SCRAPER_STORAGE_PATH"),
            c/233%50,
            c/89%50,
            photo.Filehash,
            photo.Extension,
          )

          file, err := os.Open(dstPath)
          if err == nil {
            info, err := file.Stat()
            if err == nil {
              if info.Size() == photo.Size {
                log.Println("file sync has been finished", src, dstPath)
                if photo.IsSynced == false {
                  h.PhotosRepository.Update(photo, "is_synced", true)
                }
                break
              }
            }
            os.Remove(dstPath)
          }

          _, err = os.Open(fmt.Sprintf(src))
          if err != nil {
            if errors.Is(err, os.ErrNotExist) {
              log.Println("cover file not exists", src)
              h.PhotosRepository.Delete(photo)
              err = h.PhotosScraperRepository.Download(comic.Cover, urlSha1)
              if err != nil {
                log.Println("cover download error", comic.Cover, err)
                continue
              }
              log.Println("cover download finished", comic.Cover)
            }
            _, err = os.Open(fmt.Sprintf(src))
            if err != nil {
              log.Println("cover open failed", err)
              continue
            }
            log.Println("photo file download again", src)
          }

          err = os.MkdirAll(dst, os.ModePerm)
          if err != nil {
            if common.FileExists(dst) {
              log.Println("file removed", dst)
              os.Remove(dst)
            }
            continue
          }

          err = common.Copy(src, dstPath)
          if err == nil {
            log.Println("file sync finished", src, dstPath)
            h.PhotosRepository.Update(photo, "is_synced", true)
          }
          break
        }
      }
    }

    var comicData *comicsRepositories.ComicData
    buf, _ := comic.Data.MarshalJSON()
    json.Unmarshal(buf, &comicData)

    var comicPhotos []*models.ComicPhoto
    comicPhotos, err = h.ComicsRepository.GetPhotos(comic.SourceId)

    for _, comicPhoto := range comicPhotos {
      dst = path.Join(
        common.GetEnvString("S3FS_STORAGE_PATH"),
        "j7tu",
        fmt.Sprintf("%v", comicPhoto.SourceId),
        fmt.Sprintf("%v", comicPhoto.ChapterId),
      )
      hash := sha1.Sum([]byte(comicPhoto.Url))
      urlSha1 := hex.EncodeToString(hash[:])
      if h.PhotosRepository.IsExists(comicPhoto.Url, urlSha1) {
        photo, err := h.PhotosRepository.Get(comicPhoto.Url, urlSha1)
        if err != nil {
          log.Println("comic photo not exists", comicPhoto.SourceId, comicPhoto.ChapterId, comicPhoto.PhotoId)
          break
        }

        if comicPhoto.PhotoId == -1 {
          dstPath = path.Join(dst, fmt.Sprintf("cover.%s", photo.Extension))
        } else {
          dstPath = path.Join(dst, fmt.Sprintf("pic_%v.%v", comicPhoto.PhotoId, photo.Extension))
        }

        c := crc32.Checksum([]byte(photo.Filehash), crc32q)
        src := fmt.Sprintf(
          "%s/photos/%d/%d/%s.%s",
          common.GetEnvString("SCRAPER_STORAGE_PATH"),
          c/233%50,
          c/89%50,
          photo.Filehash,
          photo.Extension,
        )

        file, err := os.Open(dstPath)
        if err == nil {
          info, err := file.Stat()
          if err == nil {
            if info.Size() == photo.Size {
              log.Println("file sync has been finished", src, dstPath)
              if photo.IsSynced == false {
                h.PhotosRepository.Update(photo, "is_synced", true)
              }
              continue
            }
          }
          os.Remove(dstPath)
        }

        _, err = os.Open(fmt.Sprintf(src))
        if err != nil {
          if errors.Is(err, os.ErrNotExist) {
            log.Println("photo file not exists", src)
            h.PhotosRepository.Delete(photo)
            err = h.PhotosScraperRepository.Download(comicPhoto.Url, urlSha1)
            if err != nil {
              log.Println("photo file download failed", err)
              continue
            }
          }
          _, err = os.Open(fmt.Sprintf(src))
          if err != nil {
            log.Println("photo file open failed", err)
            continue
          }
          log.Println("photo file download finished", src)
        }

        err = os.MkdirAll(dst, os.ModePerm)
        if err != nil {
          if common.FileExists(dst) {
            log.Println("file removed", dst)
            os.Remove(dst)
          }
          continue
        }

        err = common.Copy(src, dstPath)
        if err == nil {
          log.Println("photo file sync finished", src, dstPath)
          h.PhotosRepository.Update(photo, "is_synced", true)
        }
      } else {
        log.Println("comic photo not exists", comicPhoto.SourceId, comicPhoto.ChapterId, comicPhoto.PhotoId)
      }
      log.Println("task", comic.SourceId, comicPhoto.Url)
    }

    log.Println("comics fix finished", comic.SourceId)

    h.ComicsRepository.Updates(comic, map[string]interface{}{
      "status": 2,
    })

    mutex.Unlock()
  }
  return
}

func (h *ComicsHandler) Sync(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers j7tu comics sync [%v]...", limit))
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

func (h *ComicsHandler) RePackage(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers j7tu comics package [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 106,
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
    if comic.Status != 106 {
      log.Println("comic can not re package now", comic.SourceId, comic.Status)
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

    err = h.ScraperRepository.RePackage(comic)
    if err != nil {
      log.Println("err", err)
    }
    log.Println("comics re package finished", comic.SourceId)

    mutex.Unlock()
  }
  return
}

func (h *ComicsHandler) Recover() (err error) {
  dst := path.Join(common.GetEnvString("S3FS_STORAGE_PATH"), "j7tu")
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
  dst := path.Join(common.GetEnvString("S3FS_STORAGE_PATH"), "j7tu")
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
