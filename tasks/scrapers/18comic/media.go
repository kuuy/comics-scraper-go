package _8comic

import (
  "scraper.local/comics/common"
  "scraper.local/comics/tasks/scrapers/18comic/media"
)

type MediaTask struct {
  AnsqContext *common.AnsqClientContext
  PhotosTask  *media.PhotosTask
}

func NewMediaTask(ansqContext *common.AnsqClientContext) *MediaTask {
  return &MediaTask{
    AnsqContext: ansqContext,
  }
}

func (t *MediaTask) Photos() *media.PhotosTask {
  if t.PhotosTask == nil {
    t.PhotosTask = media.NewPhotosTask(t.AnsqContext)
  }
  return t.PhotosTask
}
