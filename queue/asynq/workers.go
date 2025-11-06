package asynq

import (
  "scraper.local/comics/common"
  "scraper.local/comics/queue/asynq/workers"
)

type Workers struct {
  AnsqContext *common.AnsqServerContext
}

func NewWorkers(ansqContext *common.AnsqServerContext) *Workers {
  return &Workers{
    AnsqContext: ansqContext,
  }
}

func (h *Workers) Register() error {
  workers.NewScrapers(h.AnsqContext).Register()
  return nil
}
