package scrapers

import (
  "scraper.local/comics/common"
  "scraper.local/comics/tasks/scrapers/hanime1"
)

type Hanime1Task struct {
  AnsqContext *common.AnsqClientContext
  MediaTask   *hanime1.MediaTask
}

func NewHanime1Task(ansqContext *common.AnsqClientContext) *Hanime1Task {
  return &Hanime1Task{
    AnsqContext: ansqContext,
  }
}

func (t *Hanime1Task) Media() *hanime1.MediaTask {
  if t.MediaTask == nil {
    t.MediaTask = hanime1.NewMediaTask(t.AnsqContext)
  }
  return t.MediaTask
}
