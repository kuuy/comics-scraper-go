package models

import (
  "gorm.io/gorm"
  "scraper.local/comics/models/hanime1"
)

type Hanime1 struct{}

func NewHanime1() *Hanime1 {
  return &Hanime1{}
}

func (m *Hanime1) AutoMigrate(db *gorm.DB) error {
  db.AutoMigrate(
    &hanime1.Comic{},
  )
  hanime1.NewMedia().AutoMigrate(db)
  hanime1.NewTasks().AutoMigrate(db)
  return nil
}
