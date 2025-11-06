package comicbox

import (
  "gorm.io/gorm"
  "scraper.local/comics/models/comicbox/media"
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
