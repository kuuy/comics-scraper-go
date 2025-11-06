package wnacg

import (
  "scraper.local/comics/common"
  "scraper.local/comics/tasks/scrapers/wnacg/comics"
)

type ComicsTask struct {
  AnsqContext  *common.AnsqClientContext
  ChaptersTask *comics.ChaptersTask
}

func NewComicsTask(ansqContext *common.AnsqClientContext) *ComicsTask {
  return &ComicsTask{
    AnsqContext: ansqContext,
  }
}

func (t *ComicsTask) Chapters() *comics.ChaptersTask {
  if t.ChaptersTask == nil {
    t.ChaptersTask = comics.NewChaptersTask(t.AnsqContext)
  }
  return t.ChaptersTask
}
