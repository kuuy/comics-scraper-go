package media

import (
  "context"
  "encoding/json"
  "errors"
  "fmt"
  "hash/crc32"
  "log"
  "os"
  "path"
  "regexp"
  "strconv"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  "scraper.local/comics/config"
  models "scraper.local/comics/models/18comic"
  repositories "scraper.local/comics/repositories/18comic"
  mediaRepositories "scraper.local/comics/repositories/18comic/media"
)

type PhotosHandler struct {
  Db               *gorm.DB
  Rdb              *redis.Client
  Ctx              context.Context
  Nats             *nats.Conn
  ComicsRepository *repositories.ComicsRepository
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
      h.ComicsRepository = &repositories.ComicsRepository{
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

  re := regexp.MustCompile(`\/([0-9]+)\/([^0-9]+|[0-9]+)\.|\/([0-9]+)\.`)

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
      fmt.Sprintf(config.LOCKS_TASKS_CLOUDS_18COMIC_MEDIA_PHOTOS_SYNC, photo.Filehash),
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

    var sourceId int64
    var chapterId int64
    var photoId int64
    matches := re.FindStringSubmatch(photo.Url)
    if len(matches) != 0 {
      sourceId, _ = strconv.ParseInt(matches[3], 10, 64)
      chapterId, _ = strconv.ParseInt(matches[1], 10, 64)
      photoId, _ = strconv.ParseInt(matches[2], 10, 64)
    }
    log.Println("sync photo now", photo.Url, sourceId, chapterId, photoId)

    if chapterId > 0 {
      comic, err = h.ComicsRepository.GetByChapter(chapterId)
    } else {
      comic, err = h.ComicsRepository.Get(sourceId)
    }
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        h.PhotosRepository.Delete(photo)
        os.Remove(src)
      }
      mutex.Unlock()
      continue
    }

    log.Println("comic find", comic.SourceId)

    dst := path.Join(
      common.GetEnvString("S3FS_STORAGE_PATH"),
      "18comic",
      fmt.Sprintf("%v", comic.SourceId),
    )
    log.Println("dst", dst)

    if chapterId > 0 {
      var comicData *repositories.ComicData
      buf, _ := comic.Data.MarshalJSON()
      json.Unmarshal(buf, &comicData)
      for i, chapter := range comicData.Chapters {
        if chapter.ID == chapterId {
          dst = path.Join(dst, fmt.Sprintf("%d", i+1))
          break
        }
      }
    }

    err = os.MkdirAll(dst, os.ModePerm)
    if err != nil {
      mutex.Unlock()
      continue
    }

    if chapterId > 0 {
      dst = path.Join(dst, fmt.Sprintf("pic_%d.%s", photoId-1, photo.Extension))
    } else {
      dst = path.Join(dst, fmt.Sprintf("cover.%s", photo.Extension))
    }
    file, err = os.Open(dst)
    if err == nil {
      info, err = file.Stat()
      if err == nil {
        if info.Size() == photo.Size {
          log.Println("file sync has been finished", src, dst)
          h.PhotosRepository.Update(photo, "is_synced", true)
          os.Remove(src)
          mutex.Unlock()
          continue
        }
      }
      os.Remove(dst)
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

    err = common.Copy(src, dst)
    if err == nil {
      log.Println("file sync finished", src, dst)
      h.PhotosRepository.Update(photo, "is_synced", true)
      if chapterId > 0 {
        var comicPhoto *models.ComicPhoto
        comicPhoto, err = h.ComicsRepository.GetChapterPhoto(comic.SourceId, chapterId, photo.Url, photo.UrlSha1)
        if err == nil {
          h.ComicsRepository.UpdatePhoto(comicPhoto, "status", 6)
        }
      }
      os.Remove(src)
    }

    mutex.Unlock()
  }

  return
}
