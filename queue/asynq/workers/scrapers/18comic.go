package scrapers

import (
  "scraper.local/comics/common"
  "scraper.local/comics/queue/asynq/workers/scrapers/18comic"
)

type _8Comic struct {
  AnsqContext *common.AnsqServerContext
}

func New18Comic(ansqContext *common.AnsqServerContext) *_8Comic {
  return &_8Comic{
    AnsqContext: ansqContext,
  }
}

func (h *_8Comic) Register() error {
  _8comic.NewMedia(h.AnsqContext).Register()
  return nil
}
