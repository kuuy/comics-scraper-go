package comics

import (
  "encoding/json"
  "github.com/hibiken/asynq"
  "scraper.local/comics/config"
)

type Chapters struct{}

func (h *Chapters) Process(sourceId int64, chapterId int64) (*asynq.Task, error) {
  payload, err := json.Marshal(ProcessPayload{sourceId, chapterId})
  if err != nil {
    return nil, err
  }
  return asynq.NewTask(config.ASYNQ_JOBS_SCRAPERS_WNACG_COMICS_CHAPTERS_PROCESS, payload), nil
}
