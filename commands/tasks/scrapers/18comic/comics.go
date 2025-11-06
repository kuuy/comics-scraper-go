package _8comic

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "encoding/json"
  "errors"
  "fmt"
  "hash/crc32"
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

  "scraper.local/comics/commands/tasks/scrapers/18comic/comics"
  "scraper.local/comics/common"
  "scraper.local/comics/config"
  "scraper.local/comics/grpc/services"
  models "scraper.local/comics/models/18comic"
  mediaModels "scraper.local/comics/models/18comic/media"
  "scraper.local/comics/repositories"
  comicsRepositories "scraper.local/comics/repositories/18comic"
  mediaRepositories "scraper.local/comics/repositories/18comic/media"
  scrapersRepositories "scraper.local/comics/repositories/scrapers/18comic"
  mediaScrapersRepositories "scraper.local/comics/repositories/scrapers/18comic/media"
  mediaTasksRepositories "scraper.local/comics/repositories/scrapers/18comic/tasks/media"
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
      h.ScraperRepository.ComicsRepository = h.ComicsRepository
      h.ScraperRepository.PhotosRepository = h.PhotosRepository
      h.ScraperRepository.PhotosTasksRepository = &mediaTasksRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.PhotosScraperRepository = &mediaScrapersRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.PhotosScraperRepository.BlobRepository = &repositories.BlobRepository{}
      h.PhotosScraperRepository.BlobRepository.Service = &services.Blob{
        Ctx: h.Ctx,
      }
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
        Name:  "repair",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Repair(limit); err != nil {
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
        Name:  "fast",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Fast(limit); err != nil {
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
        Name:  "fix-photos",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.FixPhotos(limit); err != nil {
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
      comics.NewChaptersCommand(),
    },
  }
}

func (h *ComicsHandler) Listings() (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 18comic comics listing..."))
  err = h.ScraperRepository.Listings(1)
  return
}

func (h *ComicsHandler) Detail(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 18comic comics listing [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 0,
  }
  comics := h.ComicsRepository.Ranking(
    []string{"source_id"},
    conditions,
    "",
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
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18COMIC_COMICS_DETAIL, comic.ID),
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

func (h *ComicsHandler) Repair(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 18comic comics repair [%v]...", limit))
  conditions := map[string]interface{}{
    "status": []int{1, 2, 3, 5, 6, 22, 106},
  }
  comics := h.ComicsRepository.Ranking(
    []string{"source_id"},
    conditions,
    "",
    1,
    limit,
  )
  for _, comic := range comics {
    comic, err = h.ComicsRepository.Get(comic.SourceId)
    if err != nil {
      continue
    }
    if len(comic.Tags) > 0 {
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18COMIC_COMICS_DETAIL, comic.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comics clean [%v] has been locked...", comic.SourceId))
      continue
    }

    err = h.ScraperRepository.Repair(comic.SourceId)
    if err != nil {
      log.Println("err", err)
    }
    log.Println("task", comic.SourceId)

    mutex.Unlock()
  }
  return
}

func (h *ComicsHandler) Download(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 18comic comics download [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 2,
  }
  comics := h.ComicsRepository.Ranking(
    []string{
      "source_id",
    },
    conditions,
    "",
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
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18COMIC_COMICS_DOWNLOAD, comic.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comics download [%v] has been locked...", comic.SourceId))
      continue
    }

    isScrapped := true

    hash := sha1.Sum([]byte(comic.Cover))
    urlSha1 := hex.EncodeToString(hash[:])
    if !h.PhotosRepository.IsExists(comic.Cover, urlSha1) {
      err = h.PhotosScraperRepository.Download(comic.Cover, urlSha1)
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
        hash = sha1.Sum([]byte(photo.Url))
        urlSha1 = hex.EncodeToString(hash[:])
        if !h.PhotosRepository.IsExists(photo.Url, urlSha1) {
          if comic.SourceId < 220980 {
            log.Println("download", photo.Url)
            err = h.PhotosScraperRepository.Download(photo.Url, urlSha1)
          } else {
            log.Println("decode", photo.Url)
            err = h.PhotosScraperRepository.Decode(photo.Url, urlSha1)
          }
          if err != nil {
            if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
              isNotFound = true
            } else if strings.HasSuffix(err.Error(), "unknow filetype") {
              isNotFound = true
            } else if strings.HasSuffix(err.Error(), "code = Code(500) desc = decrypt failure") {
              isNotFound = true
            } else if strings.HasSuffix(err.Error(), "code = Code(500) desc = blob adjust failure") {
              isNotFound = true
            } else {
              if strings.HasSuffix(err.Error(), "status[204 No Content] code[204]") {
                log.Println("photo 204 no content", comic.SourceId, photo.Url)
                h.ComicsRepository.UpdatePhoto(photo, "status", 204)
              } else {
                log.Println("photo download err", photo.Url, err)
              }
              isScrapped = false
            }
          }
          if isNotFound {
            log.Println("photo not exists", err)
            h.ComicsRepository.Updates(comic, map[string]interface{}{
              "data": common.JSONMap(comicData),
            })
            h.ComicsRepository.UpdatePhoto(photo, "status", 4)
          }
        }
      }
      log.Println("task", comic.SourceId, chapter.ID)
    }

    if isScrapped {
      h.ComicsRepository.Update(comic, "status", 3)
    }

    log.Println("comics download finished", comic.SourceId, isScrapped)

    mutex.Unlock()
  }
  return
}

func (h *ComicsHandler) Fast(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 18comic comics fast download [%v]...", limit))

  var comicPhotos []*models.ComicPhoto
  h.Db.Model(&models.ComicPhoto{}).Select(
    []string{"id"},
  ).Where(
    "status=2",
  ).Limit(
    limit,
  ).Find(&comicPhotos)

  for _, comicPhoto := range comicPhotos {
    comicPhoto, err = h.ComicsRepository.FindPhoto(comicPhoto.ID)
    if err != nil {
      continue
    }
    if comicPhoto.Status != 2 {
      log.Println("comic can not download now", comicPhoto.ID, comicPhoto.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18COMIC_COMICS_DOWNLOAD, comicPhoto.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comics download [%v] has been locked...", comicPhoto.ID))
      continue
    }

    if !h.PhotosRepository.IsExists(comicPhoto.Url, comicPhoto.UrlSha1) {
      if comicPhoto.SourceId < 220980 {
        log.Println("download", comicPhoto.Url)
        err = h.PhotosScraperRepository.Download(comicPhoto.Url, comicPhoto.UrlSha1)
      } else {
        log.Println("decode", comicPhoto.Url)
        err = h.PhotosScraperRepository.Decode(comicPhoto.Url, comicPhoto.UrlSha1)
      }
      if err != nil {
        if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
          h.ComicsRepository.UpdatePhoto(comicPhoto, "status", 4)
        } else if strings.HasSuffix(err.Error(), "status[204 No Content] code[204]") {
          h.ComicsRepository.UpdatePhoto(comicPhoto, "status", 204)
        } else if strings.HasSuffix(err.Error(), "unknow filetype") {
          h.ComicsRepository.UpdatePhoto(comicPhoto, "status", 4)
        } else if strings.HasSuffix(err.Error(), "code = Code(500) desc = decrypt failure") {
          h.ComicsRepository.UpdatePhoto(comicPhoto, "status", 4)
        } else if strings.HasSuffix(err.Error(), "code = Code(500) desc = blob adjust failure") {
          h.ComicsRepository.UpdatePhoto(comicPhoto, "status", 4)
        }
      }
    }

    log.Println("comics fast finished", comicPhoto.ID, comicPhoto.SourceId)

    mutex.Unlock()
  }

  return
}

func (h *ComicsHandler) Fix(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 18comic comics fix [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 22,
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
    if comic.Status != 22 {
      log.Println("comic can not fix now", comic.SourceId, comic.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18COMIC_COMICS_FIX, comic.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comics download [%v] has been locked...", comic.ID))
      continue
    }

    crc32q := crc32.MakeTable(0xD5828281)

    dst := path.Join(
      common.GetEnvString("S3FS_STORAGE_PATH"),
      "18comic",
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
              err = h.PhotosScraperRepository.FixDownload(photo)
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
    comicPhotos = h.ComicsRepository.GetPhotos(comic.SourceId, []int{2, 6})

    for _, comicPhoto := range comicPhotos {
      hash := sha1.Sum([]byte(comicPhoto.Url))
      urlSha1 := hex.EncodeToString(hash[:])
      if h.PhotosRepository.IsExists(comicPhoto.Url, urlSha1) {
        photo, err := h.PhotosRepository.Get(comicPhoto.Url, urlSha1)
        if err != nil {
          log.Println("comic photo not exists", comicPhoto.SourceId, comicPhoto.ChapterId, comicPhoto.PhotoId)
          break
        }

        for i, chapter := range comicData.Chapters {
          if chapter.ID == comicPhoto.ChapterId {
            dir := path.Join(dst, fmt.Sprintf("%d", comicPhoto.ChapterId))
            target := path.Join(dst, fmt.Sprintf("%d", i+1))
            if _, err := os.Stat(dir); err == nil {
              os.Rename(dir, target)
            }
            dstPath = path.Join(
              target,
              fmt.Sprintf("pic_%v.%v", comicPhoto.PhotoId, photo.Extension),
            )
            break
          }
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
              h.ComicsRepository.UpdatePhoto(comicPhoto, "status", 106)
              continue
            }
          }
          os.Remove(dstPath)
        }

        _, err = os.Open(src)
        if err != nil {
          if errors.Is(err, os.ErrNotExist) {
            log.Println("photo file not exists", src)
            if comic.SourceId < 220980 {
              log.Println("download", photo.Url)
              err = h.PhotosScraperRepository.FixDownload(photo)
            } else {
              log.Println("decode", photo.Url)
              err = h.PhotosScraperRepository.FixDecode(photo)
            }
            if err != nil {
              log.Println("photo file download failed", err)
              continue
            }
          }
          log.Println("photo file download okay", photo.Url, photo.Filehash, src)
        }

        err = os.MkdirAll(path.Dir(dstPath), os.ModePerm)
        if err != nil {
          if common.FileExists(path.Dir(dstPath)) {
            log.Println("file removed", path.Dir(dstPath))
            os.Remove(path.Dir(dstPath))
          }
          log.Println("photo file start error", photo.Url, photo.Filehash, src, err)
          continue
        }

        log.Println("photo file sync now", photo.Url, photo.Filehash, src)

        err = common.Copy(src, dstPath)
        if err == nil {
          log.Println("photo file sync finished", src, dstPath)
        } else {
          log.Println("photo file sync failed", src, dstPath, err)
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

func (h *ComicsHandler) FixPhotos(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 18comic comics fix photos [%v]...", limit))
  status := 2004
  if common.GetEnvInt("SCRAPER_STORAGE_NODE") == 100 {
    status = 2000
  }
  comicPhotos := h.ComicsRepository.GetPhotos(0, status)
  log.Println("comic photos", len(comicPhotos), status)

  var comic *models.Comic
  for _, comicPhoto := range comicPhotos {
    comic, err = h.ComicsRepository.Get(comicPhoto.SourceId)
    if err != nil {
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18COMIC_COMICS_FIX, comicPhoto.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comics download [%v] has been locked...", comic.ID))
      continue
    }

    crc32q := crc32.MakeTable(0xD5828281)

    dst := path.Join(
      common.GetEnvString("S3FS_STORAGE_PATH"),
      "18comic",
      fmt.Sprintf("%v", comic.SourceId),
    )

    var comicData *comicsRepositories.ComicData
    buf, _ := comic.Data.MarshalJSON()
    json.Unmarshal(buf, &comicData)

    for i, chapter := range comicData.Chapters {
      if chapter.ID == comicPhoto.ChapterId {
        dst = path.Join(dst, fmt.Sprintf("%d", i+1))
        break
      }
    }

    log.Println("dst", dst)

    isNotFound := false

    var photo *mediaModels.Photo
    if h.PhotosRepository.IsExists(comicPhoto.Url, comicPhoto.UrlSha1) {
      photo, err = h.PhotosRepository.Get(comicPhoto.Url, comicPhoto.UrlSha1)
      if err != nil {
        log.Println("comic photo not exists", comicPhoto.SourceId, comicPhoto.ChapterId, comicPhoto.PhotoId)
        break
      }

      dstPath := path.Join(
        dst,
        fmt.Sprintf("pic_%v.%v", comicPhoto.PhotoId, photo.Extension),
      )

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
            h.ComicsRepository.UpdatePhoto(comicPhoto, "status", 106)
            continue
          }
        }
        os.Remove(dstPath)
      }

      _, err = os.Open(src)
      if err != nil {
        if errors.Is(err, os.ErrNotExist) {
          log.Println("photo file not exists", src)
          if comic.SourceId < 220980 {
            log.Println("download", photo.Url)
            err = h.PhotosScraperRepository.FixDownload(photo)
          } else {
            log.Println("decode", photo.Url)
            err = h.PhotosScraperRepository.FixDecode(photo)
          }
          if err != nil {
            log.Println("photo file download failed", err)
            continue
          }
        }
        log.Println("photo file download okay", photo.Url, photo.Filehash, src)
      }

      err = os.MkdirAll(path.Dir(dstPath), os.ModePerm)
      if err != nil {
        if common.FileExists(path.Dir(dstPath)) {
          log.Println("file removed", path.Dir(dstPath))
          os.Remove(path.Dir(dstPath))
        }
        log.Println("photo file start error", photo.Url, photo.Filehash, src, err)
        continue
      }

      log.Println("photo file sync now", photo.Url, photo.Filehash, src)

      err = common.Copy(src, dstPath)
      if err == nil {
        log.Println("photo file sync finished", src, dstPath)
      } else {
        log.Println("photo file sync failed", src, dstPath, err)
      }
    } else {
      log.Println("comic photo not exists", comicPhoto.SourceId, comicPhoto.ChapterId, comicPhoto.PhotoId)
      if comic.SourceId < 220980 {
        log.Println("download", comicPhoto.Url)
        err = h.PhotosScraperRepository.Download(comicPhoto.Url, comicPhoto.UrlSha1)
      } else {
        log.Println("decode", comicPhoto.Url)
        err = h.PhotosScraperRepository.Decode(comicPhoto.Url, comicPhoto.UrlSha1)
      }
      if err != nil {
        if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
          isNotFound = true
        } else if strings.HasSuffix(err.Error(), "unknow filetype") {
          isNotFound = true
        } else if strings.HasSuffix(err.Error(), "code = Code(500) desc = decrypt failure") {
          isNotFound = true
        } else if strings.HasSuffix(err.Error(), "code = Code(500) desc = blob adjust failure") {
          isNotFound = true
        } else {
          if strings.HasSuffix(err.Error(), "status[204 No Content] code[204]") {
            log.Println("photo 204 no content", comic.SourceId, comicPhoto.Url)
            status = 2004
            if common.GetEnvInt("SCRAPER_STORAGE_NODE") == 100 {
              status = 2404
            }
            h.ComicsRepository.UpdatePhoto(comicPhoto, "status", status)
          } else {
            log.Println("photo download err", comicPhoto.Url, err)
          }
        }
      }
      if isNotFound {
        log.Println("photo not exists", err)
        h.ComicsRepository.UpdatePhoto(comicPhoto, "status", 4)
      }
    }

    log.Println("comics photo fix finished", comicPhoto.SourceId, comicPhoto.Url)

    mutex.Unlock()
  }

  return
}

func (h *ComicsHandler) Package(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 18comic comics package [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 3,
  }
  comics := h.ComicsRepository.Ranking(
    []string{
      "source_id",
    },
    conditions,
    "",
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
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18COMIC_COMICS_PACKAGE, comic.ID),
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

func (h *ComicsHandler) RePackage(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 18comic comics re package [%v]...", limit))
  conditions := map[string]interface{}{
    "status": []int{1, 2, 3, 4, 6, 9, 106, 209, 206, 306},
  }
  comics := h.ComicsRepository.Ranking(
    []string{
      "source_id",
    },
    conditions,
    "",
    1,
    limit,
  )
  for _, comic := range comics {
    comic, err = h.ComicsRepository.Get(comic.SourceId)
    if err != nil {
      continue
    }
    //if comic.Status != 9 {
    //  log.Println("comic can not re package now", comic.SourceId, comic.Status)
    //  continue
    //}

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18COMIC_COMICS_PACKAGE, comic.ID),
    )
    if !mutex.Lock(15 * time.Minute) {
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

func (h *ComicsHandler) Clean(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 18comic comics clean [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 2,
  }
  comics := h.ComicsRepository.Ranking(
    []string{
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
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18COMIC_COMICS_CLEAN, comic.ID),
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

func (h *ComicsHandler) Sync(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 18comic comics sync [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 5,
  }
  comics := h.ComicsRepository.Ranking(
    []string{
      "source_id",
    },
    conditions,
    "",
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
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18COMIC_COMICS_SYNC, comic.ID),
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

func (h *ComicsHandler) Check(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 18comic comics check [%v]...", limit))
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
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18COMIC_COMICS_CHECK, comic.ID),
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
