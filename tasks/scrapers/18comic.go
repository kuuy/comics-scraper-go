package scrapers

import (
  "scraper.local/comics/common"
  "scraper.local/comics/tasks/scrapers/18comic"
)

type Comic18Task struct {
  AnsqContext *common.AnsqClientContext
  MediaTask   *_8comic.MediaTask
}

func New18comicTask(ansqContext *common.AnsqClientContext) *Comic18Task {
  return &Comic18Task{
    AnsqContext: ansqContext,
  }
}

func (t *Comic18Task) Media() *_8comic.MediaTask {
  if t.MediaTask == nil {
    t.MediaTask = _8comic.NewMediaTask(t.AnsqContext)
  }
  return t.MediaTask
}
