package media

import (
  "context"
  "errors"
  "fmt"
  "hash/crc32"
  "log"
  "os"
  "path"
  "path/filepath"
  "strconv"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  "scraper.local/comics/config"
  models "scraper.local/comics/models/j7tu"
  comicsRepositories "scraper.local/comics/repositories/j7tu"
  mediaRepositories "scraper.local/comics/repositories/j7tu/media"
)

type PhotosHandler struct {
  Db               *gorm.DB
  Rdb              *redis.Client
  Ctx              context.Context
  Nats             *nats.Conn
  ComicsRepository *comicsRepositories.ComicsRepository
  PhotosRepository *mediaRepositories.PhotosRepository
}

func NewPhotosCommand() *cli.Command {
  var h PhotosHandler
  return &cli.Command{
    Name:  "photos",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = PhotosHandler{
        Db:  common.NewDB(),
        Rdb: common.NewRedis(),
        Ctx: context.Background(),
      }
      h.ComicsRepository = &comicsRepositories.ComicsRepository{
        Db: h.Db,
      }
      h.PhotosRepository = &mediaRepositories.PhotosRepository{
        Db: h.Db,
      }
      return nil
    },
    Subcommands: []*cli.Command{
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
    },
  }
}

func (h *PhotosHandler) Sync(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks clouds media photos syncing..."))

  var file *os.File
  var info os.FileInfo
  var comic *models.Comic
  crc32q := crc32.MakeTable(0xD5828281)
  timestamp := time.Now().Add(-15 * time.Minute).Unix()

  conditions := map[string]interface{}{
    "node":      common.GetEnvInt("SCRAPER_STORAGE_NODE"),
    "is_synced": false,
  }

  photos := h.PhotosRepository.Ranking(
    []string{"id"},
    conditions,
    "",
    1,
    limit,
  )
  for _, photo := range photos {
    photo, err = h.PhotosRepository.Find(photo.ID)
    if err != nil {
      continue
    }
    if photo.IsSynced == true {
      log.Println("photo has been synced", photo.Node, photo.Url)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_CLOUDS_18P_MEDIA_PHOTOS_SYNC, photo.Filehash),
    )
    if !mutex.Lock(30 * time.Second) {
      continue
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

    var dstPaths []string

    comic, err = h.ComicsRepository.GetByCover(photo.Url)
    if err == nil {
      dst := path.Join(
        common.GetEnvString("S3FS_STORAGE_PATH"),
        "j7tu",
        fmt.Sprintf("%v", comic.SourceId),
      )
      dstPaths = append(dstPaths, path.Join(dst, fmt.Sprintf("cover.%s", photo.Extension)))
    }

    var comicPhotos []*models.ComicPhoto
    comicPhotos, err = h.ComicsRepository.GetPhotosByUrl(photo.Url, photo.UrlSha1)

    for _, comicPhoto := range comicPhotos {
      dst := path.Join(
        common.GetEnvString("S3FS_STORAGE_PATH"),
        "j7tu",
        fmt.Sprintf("%v", comicPhoto.SourceId),
      )
      var comicData *comicsRepositories.ComicData
      for i, chapter := range comicData.Chapters {
        if chapter.ID == comicPhoto.ChapterId {
          dst = path.Join(dst, fmt.Sprintf("%d", i+1))
          break
        }
      }
      if comicPhoto.PhotoId == -1 {
        dstPaths = append(dstPaths, path.Join(dst, fmt.Sprintf("cover.%s", photo.Extension)))
      } else {
        dstPaths = append(dstPaths, path.Join(dst, fmt.Sprintf("pic_%v.%v", comicPhoto.PhotoId, photo.Extension)))
      }
    }

    if len(dstPaths) == 0 {
      h.PhotosRepository.Delete(photo)
      os.Remove(src)
      log.Println("show photo not found", comic.SourceId, photo.Url)
      mutex.Unlock()
      continue
    }

    canRemove := true
    for _, dstPath := range dstPaths {
      file, err = os.Open(dstPath)
      if err == nil {
        info, err = file.Stat()
        if err == nil {
          if info.Size() == photo.Size {
            log.Println("file sync has been finished", src, dstPath)
            h.PhotosRepository.Update(photo, "is_synced", true)
            continue
          }
        }
        os.Remove(dstPath)
      }

      _, err = os.Open(fmt.Sprintf(src))
      if err != nil {
        if errors.Is(err, os.ErrNotExist) {
          log.Println("photo file not exists", src)
          if photo.UpdatedAt.Unix() < timestamp {
            h.PhotosRepository.Delete(photo)
          }
        }
        mutex.Unlock()
        continue
      }

      dst := filepath.Dir(dstPath)
      err = os.MkdirAll(dst, os.ModePerm)
      if err != nil {
        if common.FileExists(dst) {
          log.Println("file removed", dst)
          os.Remove(dst)
        }
        mutex.Unlock()
        continue
      }

      err = common.Copy(src, dstPath)
      if err == nil {
        log.Println("file sync finished", src, dstPath)
        h.PhotosRepository.Update(photo, "is_synced", true)
      } else {
        canRemove = false
      }
    }

    if canRemove {
      os.Remove(src)
    }

    mutex.Unlock()
  }

  return
}
