package tasks

import (
  "scraper.local/comics/common"
  "scraper.local/comics/tasks/scrapers"
)

type ScrapersTask struct {
  AnsqContext *common.AnsqClientContext
  Comic18Task *scrapers.Comic18Task
  P18Task     *scrapers.P18Task
  WnacgTask   *scrapers.WnacgTask
  Hanime1Task *scrapers.Hanime1Task
}

func NewScrapersTask(ansqContext *common.AnsqClientContext) *ScrapersTask {
  return &ScrapersTask{
    AnsqContext: ansqContext,
  }
}

func (t *ScrapersTask) Comic18() *scrapers.Comic18Task {
  if t.Comic18Task == nil {
    t.Comic18Task = scrapers.New18comicTask(t.AnsqContext)
  }
  return t.Comic18Task
}

func (t *ScrapersTask) P18() *scrapers.P18Task {
  if t.P18Task == nil {
    t.P18Task = scrapers.New18pTask(t.AnsqContext)
  }
  return t.P18Task
}

func (t *ScrapersTask) Wnacg() *scrapers.WnacgTask {
  if t.WnacgTask == nil {
    t.WnacgTask = scrapers.NewWnacgTask(t.AnsqContext)
  }
  return t.WnacgTask
}

func (t *ScrapersTask) Hanime1() *scrapers.Hanime1Task {
  if t.Hanime1Task == nil {
    t.Hanime1Task = scrapers.NewHanime1Task(t.AnsqContext)
  }
  return t.Hanime1Task
}
