package models

import (
  "gorm.io/gorm"
  "scraper.local/comics/models/loveboy"
)

type Loveboy struct{}

func NewLoveboy() *Loveboy {
  return &Loveboy{}
}

func (m *Loveboy) AutoMigrate(db *gorm.DB) error {
  db.AutoMigrate(
    &loveboy.Comic{},
  )
  loveboy.NewMedia().AutoMigrate(db)
  loveboy.NewTasks().AutoMigrate(db)
  return nil
}
