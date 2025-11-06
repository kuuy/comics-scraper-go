package wnacg

import (
  "scraper.local/comics/common"
  "scraper.local/comics/queue/asynq/workers/scrapers/wnacg/comics"
)

type Comics struct {
  AnsqContext *common.AnsqServerContext
}

func NewComics(ansqContext *common.AnsqServerContext) *Comics {
  return &Comics{
    AnsqContext: ansqContext,
  }
}

func (h *Comics) Register() error {
  comics.NewChapters(h.AnsqContext).Register()
  return nil
}
