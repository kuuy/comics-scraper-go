package models

import (
  "gorm.io/gorm"
  _8p "scraper.local/comics/models/18p"
)

type _8P struct{}

func New18P() *_8P {
  return &_8P{}
}

func (m *_8P) AutoMigrate(db *gorm.DB) error {
  db.AutoMigrate(
    &_8p.Comic{},
    &_8p.ComicPhoto{},
  )
  _8p.NewMedia().AutoMigrate(db)
  _8p.NewTasks().AutoMigrate(db)
  return nil
}
