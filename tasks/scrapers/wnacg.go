package scrapers

import (
  "scraper.local/comics/common"
  "scraper.local/comics/tasks/scrapers/wnacg"
)

type WnacgTask struct {
  AnsqContext *common.AnsqClientContext
  ComicsTask  *wnacg.ComicsTask
  MediaTask   *wnacg.MediaTask
}

func NewWnacgTask(ansqContext *common.AnsqClientContext) *WnacgTask {
  return &WnacgTask{
    AnsqContext: ansqContext,
  }
}

func (t *WnacgTask) Comics() *wnacg.ComicsTask {
  if t.ComicsTask == nil {
    t.ComicsTask = wnacg.NewComicsTask(t.AnsqContext)
  }
  return t.ComicsTask
}

func (t *WnacgTask) Media() *wnacg.MediaTask {
  if t.MediaTask == nil {
    t.MediaTask = wnacg.NewMediaTask(t.AnsqContext)
  }
  return t.MediaTask
}
