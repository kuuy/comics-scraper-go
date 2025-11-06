package media

import (
  "context"
  "encoding/json"
  "errors"
  "fmt"
  "io"
  "log"
  "strings"
  "time"

  "github.com/hibiken/asynq"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  "scraper.local/comics/config"
  "scraper.local/comics/grpc/services"
  "scraper.local/comics/repositories"
  mediaRepositories "scraper.local/comics/repositories/18comic/media"
  scrapersRepositories "scraper.local/comics/repositories/scrapers/18comic/media"
  tasksRepositories "scraper.local/comics/repositories/scrapers/18comic/tasks/media"
)

type Photos struct {
  AnsqContext        *common.AnsqServerContext
  Repository         *tasksRepositories.PhotosRepository
  PhotosRepository   *mediaRepositories.PhotosRepository
  ScrapersRepository *scrapersRepositories.PhotosRepository
}

func NewPhotos(ansqContext *common.AnsqServerContext) *Photos {
  h := &Photos{
    AnsqContext: ansqContext,
  }
  h.Repository = &tasksRepositories.PhotosRepository{
    Db: h.AnsqContext.Db,
  }
  h.PhotosRepository = &mediaRepositories.PhotosRepository{
    Db: h.AnsqContext.Db,
  }
  h.ScrapersRepository = &scrapersRepositories.PhotosRepository{
    Db: h.AnsqContext.Db,
  }
  h.ScrapersRepository.BlobRepository = &repositories.BlobRepository{}
  h.ScrapersRepository.BlobRepository.Service = &services.Blob{
    Ctx: h.AnsqContext.Ctx,
  }
  return h
}

func (h *Photos) Process(ctx context.Context, t *asynq.Task) error {
  var payload ProcessPayload
  json.Unmarshal(t.Payload(), &payload)

  mutex := common.NewMutex(
    h.AnsqContext.Rdb,
    h.AnsqContext.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_18COMIC_MEDIA_PHOTOS_PROCESS, payload.UrlSha1),
  )
  if !mutex.Lock(30 * time.Second) {
    return nil
  }
  defer mutex.Unlock()

  if task, err := h.Repository.Get(payload.Url, payload.UrlSha1); err == nil {
    _, err := h.PhotosRepository.Get(payload.Url, payload.UrlSha1)
    if errors.Is(err, gorm.ErrRecordNotFound) {
      err := h.ScrapersRepository.Download(task.Url, task.UrlSha1)
      if err != nil {
        if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
          h.AnsqContext.Rdb.ZRem(h.AnsqContext.Ctx, config.REDIS_KEY_SCRAPRES_18COMIC_MEDIA_PHOTOS, payload.Url)
          h.Repository.Update(task, "status", 4)
        } else if strings.HasSuffix(err.Error(), "unknow filetype") {
          h.AnsqContext.Rdb.ZRem(h.AnsqContext.Ctx, config.REDIS_KEY_SCRAPRES_18COMIC_MEDIA_PHOTOS, payload.Url)
          h.Repository.Update(task, "status", 4)
        } else if strings.HasSuffix(err.Error(), "code = Code(500) desc = decrypt failure") {
          h.AnsqContext.Rdb.ZRem(h.AnsqContext.Ctx, config.REDIS_KEY_SCRAPRES_18COMIC_MEDIA_PHOTOS, payload.Url)
          h.Repository.Update(task, "status", 4)
        } else if errors.Is(err, io.EOF) {
          h.AnsqContext.Rdb.ZRem(h.AnsqContext.Ctx, config.REDIS_KEY_SCRAPRES_18COMIC_MEDIA_PHOTOS, payload.Url)
          h.Repository.Update(task, "status", 4)
        }
        log.Println("error", err.Error())
        return nil
      }
    } else if err != nil {
      log.Println("error", err.Error())
      return nil
    }
    h.AnsqContext.Rdb.ZRem(h.AnsqContext.Ctx, config.REDIS_KEY_SCRAPRES_18COMIC_MEDIA_PHOTOS, payload.Url)
    h.Repository.Delete(task.ID)
  }

  return nil
}

func (h *Photos) Register() error {
  h.AnsqContext.Mux.HandleFunc(config.ASYNQ_JOBS_SCRAPERS_18COMIC_MEDIA_PHOTOS_PROCESS, h.Process)
  return nil
}
