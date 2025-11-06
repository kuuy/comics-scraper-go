package _8comic

import (
  "scraper.local/comics/common"
  "scraper.local/comics/queue/asynq/workers/scrapers/18comic/media"
)

type Media struct {
  AnsqContext *common.AnsqServerContext
}

func NewMedia(ansqContext *common.AnsqServerContext) *Media {
  return &Media{
    AnsqContext: ansqContext,
  }
}

func (h *Media) Register() error {
  media.NewPhotos(h.AnsqContext).Register()
  return nil
}
