package scrapers

import (
  "scraper.local/comics/common"
  "scraper.local/comics/queue/asynq/workers/scrapers/hanime1"
)

type Hanime1 struct {
  AnsqContext *common.AnsqServerContext
}

func NewHanime1(ansqContext *common.AnsqServerContext) *Hanime1 {
  return &Hanime1{
    AnsqContext: ansqContext,
  }
}

func (h *Hanime1) Register() error {
  hanime1.NewMedia(h.AnsqContext).Register()
  return nil
}
