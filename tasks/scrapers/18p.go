package scrapers

import (
  "scraper.local/comics/common"
  "scraper.local/comics/tasks/scrapers/18p"
)

type P18Task struct {
  AnsqContext *common.AnsqClientContext
  MediaTask   *_8p.MediaTask
}

func New18pTask(ansqContext *common.AnsqClientContext) *P18Task {
  return &P18Task{
    AnsqContext: ansqContext,
  }
}

func (t *P18Task) Media() *_8p.MediaTask {
  if t.MediaTask == nil {
    t.MediaTask = _8p.NewMediaTask(t.AnsqContext)
  }
  return t.MediaTask
}
