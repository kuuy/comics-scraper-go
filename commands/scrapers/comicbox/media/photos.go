package media

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "fmt"
  "log"

  "github.com/go-redis/redis/v8"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  "scraper.local/comics/grpc/services"
  "scraper.local/comics/repositories"
  mediaRepositories "scraper.local/comics/repositories/comicbox/media"
  scrapersRepositories "scraper.local/comics/repositories/scrapers/comicbox/media"
)

type PhotosHandler struct {
  Db               *gorm.DB
  Rdb              *redis.Client
  Ctx              context.Context
  Repository       *scrapersRepositories.PhotosRepository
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
      h.Repository = &scrapersRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.Repository.AesRepository = &repositories.AesRepository{}
      h.Repository.AesRepository.Service = &services.Aes{
        Ctx: h.Ctx,
      }
      h.Repository.BlobRepository = &repositories.BlobRepository{}
      h.Repository.BlobRepository.Service = &services.Blob{
        Ctx: h.Ctx,
      }
      h.PhotosRepository = &mediaRepositories.PhotosRepository{
        Db: h.Db,
      }
      return nil
    },
    Action: func(c *cli.Context) error {
      url := c.Args().Get(0)
      if url == "" {
        log.Fatal("photo url can not be empty")
        return nil
      }
      if err := h.Download(url); err != nil {
        return cli.Exit(err.Error(), 1)
      }
      return nil
    },
  }
}

func (h *PhotosHandler) Download(url string) (err error) {
  log.Println(fmt.Sprintf("photo %v scrapping...", url))
  hash := sha1.Sum([]byte(url))
  urlSha1 := hex.EncodeToString(hash[:])
  if h.PhotosRepository.IsExists(url, urlSha1) {
    log.Println(fmt.Sprintf("photo %v exists", url))
    return
  }
  return h.Repository.Download(url, urlSha1)
}
