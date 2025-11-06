package scrapers

import (
  "scraper.local/comics/common"
  "scraper.local/comics/queue/asynq/workers/scrapers/wnacg"
)

type Wnacg struct {
  AnsqContext *common.AnsqServerContext
}

func NewWnacg(ansqContext *common.AnsqServerContext) *Wnacg {
  return &Wnacg{
    AnsqContext: ansqContext,
  }
}

func (h *Wnacg) Register() error {
  wnacg.NewComics(h.AnsqContext).Register()
  wnacg.NewMedia(h.AnsqContext).Register()
  return nil
}
