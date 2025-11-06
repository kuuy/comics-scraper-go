package tasks

import (
  "gorm.io/gorm"
  "scraper.local/comics/models/wnacg/tasks/media"
)

type Media struct{}

func NewMedia() *Media {
  return &Media{}
}

func (m *Media) AutoMigrate(db *gorm.DB) error {
  db.AutoMigrate(
    &media.Photo{},
  )
  return nil
}
