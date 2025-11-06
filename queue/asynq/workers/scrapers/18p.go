package scrapers

import (
  "scraper.local/comics/common"
  "scraper.local/comics/queue/asynq/workers/scrapers/18p"
)

type _8P struct {
  AnsqContext *common.AnsqServerContext
}

func New18P(ansqContext *common.AnsqServerContext) *_8P {
  return &_8P{
    AnsqContext: ansqContext,
  }
}

func (h *_8P) Register() error {
  _8p.NewMedia(h.AnsqContext).Register()
  return nil
}
