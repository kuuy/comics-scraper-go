package media

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "encoding/json"
  "fmt"
  "log"
  "strconv"
  "strings"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  "scraper.local/comics/config"
  "scraper.local/comics/grpc/services"
  "scraper.local/comics/repositories"
  comicsRepositories "scraper.local/comics/repositories/comicbox"
  mediaRepositories "scraper.local/comics/repositories/comicbox/media"
  scrapersRepositories "scraper.local/comics/repositories/scrapers/comicbox/media"
)

type PhotosHandler struct {
  Db                *gorm.DB
  Rdb               *redis.Client
  Ctx               context.Context
  Nats              *nats.Conn
  ComicsRepository  *comicsRepositories.ComicsRepository
  PhotosRepository  *mediaRepositories.PhotosRepository
  ScraperRepository *scrapersRepositories.PhotosRepository
}

func NewPhotosCommand() *cli.Command {
  var h PhotosHandler
  return &cli.Command{
    Name:  "photos",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = PhotosHandler{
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
      h.ScraperRepository = &scrapersRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.ScraperRepository.AesRepository = &repositories.AesRepository{}
      h.ScraperRepository.AesRepository.Service = &services.Aes{
        Ctx: h.Ctx,
      }
      h.ScraperRepository.BlobRepository = &repositories.BlobRepository{}
      h.ScraperRepository.BlobRepository.Service = &services.Blob{
        Ctx: h.Ctx,
      }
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

func (h *PhotosHandler) Process(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers comicbox comics chapters scrapping [%v]...", limit))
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
    2,
    limit,
  )
  for _, comic := range comics {
    comic, err = h.ComicsRepository.Get(comic.SourceId)
    if err != nil {
      continue
    }
    if comic.Status == 3 {
      log.Println("comic's media has been download", comic.SourceId, comic.Status)
      continue
    }
    if comic.Status != 2 {
      log.Println("comic's media can not download now", comic.SourceId, comic.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_COMICBOX_MEDIA_PHOTOS_PROCESS, comic.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      continue
    }

    isNotFound := false
    isScrapped := true

    hash := sha1.Sum([]byte(comic.Cover))
    urlSha1 := hex.EncodeToString(hash[:])
    if !h.PhotosRepository.IsExists(comic.Cover, urlSha1) {
      err = h.ScraperRepository.Download(comic.Cover, urlSha1)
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
          err = h.ScraperRepository.Download(url, urlSha1)
          if err != nil {
            if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
              isNotFound = true
            } else if strings.HasSuffix(err.Error(), "code = Code(500) desc = decrypt failure") {
              isNotFound = true
            } else {
              log.Println("err", err)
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

    mutex.Unlock()
  }

  return
}
