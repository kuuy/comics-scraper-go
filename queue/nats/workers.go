package nats

import (
  "scraper.local/comics/common"
  "scraper.local/comics/queue/nats/workers"
)

type Workers struct {
  NatsContext *common.NatsContext
}

func NewWorkers(natsContext *common.NatsContext) *Workers {
  return &Workers{
    NatsContext: natsContext,
  }
}

func (h *Workers) Subscribe() error {
  workers.NewTasks(h.NatsContext).Subscribe()
  return nil
}
