package models

import (
  "gorm.io/gorm"
  "scraper.local/comics/models/comicbox"
)

type ComicBox struct{}

func NewComicBox() *ComicBox {
  return &ComicBox{}
}

func (m *ComicBox) AutoMigrate(db *gorm.DB) error {
  db.AutoMigrate(
    &comicbox.Comic{},
  )
  comicbox.NewMedia().AutoMigrate(db)
  return nil
}
