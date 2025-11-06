package comics

import (
  "context"
  "encoding/json"
  "fmt"
  "gorm.io/datatypes"
  "log"
  "time"

  "github.com/hibiken/asynq"

  "scraper.local/comics/common"
  "scraper.local/comics/config"
  scrapersRepositories "scraper.local/comics/repositories/scrapers/wnacg/comics"
  repositories "scraper.local/comics/repositories/scrapers/wnacg/tasks/comics"
  comicsRepositories "scraper.local/comics/repositories/wnacg"
)

type Chapters struct {
  AnsqContext        *common.AnsqServerContext
  Repository         *repositories.ChaptersRepository
  ComicsRepository   *comicsRepositories.ComicsRepository
  ScrapersRepository *scrapersRepositories.ChaptersRepository
}

func NewChapters(ansqContext *common.AnsqServerContext) *Chapters {
  h := &Chapters{
    AnsqContext: ansqContext,
  }
  h.Repository = &repositories.ChaptersRepository{
    Db: h.AnsqContext.Db,
  }
  h.ComicsRepository = &comicsRepositories.ComicsRepository{
    Db: h.AnsqContext.Db,
  }
  h.ScrapersRepository = &scrapersRepositories.ChaptersRepository{
    Db: h.AnsqContext.Db,
  }
  return h
}

func (h *Chapters) Process(ctx context.Context, t *asynq.Task) error {
  var payload ProcessPayload
  json.Unmarshal(t.Payload(), &payload)

  mutex := common.NewMutex(
    h.AnsqContext.Rdb,
    h.AnsqContext.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_WNACG_COMICS_CHAPTERS_PROCESS, payload.SourceId, payload.ChapterId),
  )
  if !mutex.Lock(30 * time.Second) {
    return nil
  }
  defer mutex.Unlock()

  if task, err := h.Repository.Get(payload.SourceId, payload.ChapterId); err == nil {
    comic, err := h.ComicsRepository.Get(payload.SourceId)
    if err != nil {
      log.Println("error", err.Error())
    }
    photos, err := h.ScrapersRepository.Process(comic.SourceId, task.ChapterId)
    if err != nil {
      log.Println("error", err.Error())
      return nil
    }
    h.Repository.Updates(task, map[string]interface{}{
      "photos": datatypes.NewJSONSlice(photos),
      "status": 2,
    })
  }

  return nil
}

func (h *Chapters) Register() error {
  h.AnsqContext.Mux.HandleFunc(config.ASYNQ_JOBS_SCRAPERS_WNACG_COMICS_CHAPTERS_PROCESS, h.Process)
  return nil
}
