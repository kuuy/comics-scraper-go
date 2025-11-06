package hanime1

import (
  "gorm.io/gorm"
  "scraper.local/comics/models/hanime1/media"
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
