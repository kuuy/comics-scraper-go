package models

import (
  "gorm.io/gorm"
  "scraper.local/comics/models/18comic"
)

type _8Comic struct{}

func New18Comic() *_8Comic {
  return &_8Comic{}
}

func (m *_8Comic) AutoMigrate(db *gorm.DB) error {
  db.AutoMigrate(
    &_8comic.Comic{},
    &_8comic.ComicPhoto{},
  )
  _8comic.NewMedia().AutoMigrate(db)
  _8comic.NewTasks().AutoMigrate(db)
  return nil
}
