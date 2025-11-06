package workers

import (
  "scraper.local/comics/common"
  "scraper.local/comics/queue/asynq/workers/scrapers"
)

type Scrapers struct {
  AnsqContext *common.AnsqServerContext
}

func NewScrapers(ansqContext *common.AnsqServerContext) *Scrapers {
  return &Scrapers{
    AnsqContext: ansqContext,
  }
}

func (h *Scrapers) Register() error {
  scrapers.New18Comic(h.AnsqContext).Register()
  scrapers.New18P(h.AnsqContext).Register()
  scrapers.NewWnacg(h.AnsqContext).Register()
  scrapers.NewHanime1(h.AnsqContext).Register()
  return nil
}
