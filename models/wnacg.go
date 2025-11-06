package models

import (
  "gorm.io/gorm"
  "scraper.local/comics/models/wnacg"
)

type Wnacg struct{}

func NewWnacg() *Wnacg {
  return &Wnacg{}
}

func (m *Wnacg) AutoMigrate(db *gorm.DB) error {
  db.AutoMigrate(
    &wnacg.Comic{},
  )
  wnacg.NewMedia().AutoMigrate(db)
  wnacg.NewTasks().AutoMigrate(db)
  return nil
}
