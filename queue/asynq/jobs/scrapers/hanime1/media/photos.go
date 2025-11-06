package media

import (
  "encoding/json"
  "github.com/hibiken/asynq"
  "scraper.local/comics/config"
)

type Photos struct{}

func (h *Photos) Process(url string, urlSha1 string) (*asynq.Task, error) {
  payload, err := json.Marshal(ProcessPayload{url, urlSha1})
  if err != nil {
    return nil, err
  }
  return asynq.NewTask(config.ASYNQ_JOBS_SCRAPERS_HANIME1_MEDIA_PHOTOS_PROCESS, payload), nil
}
