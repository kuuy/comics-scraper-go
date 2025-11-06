package loveboy

import (
  "gorm.io/gorm"
  "scraper.local/comics/models/loveboy/tasks"
)

type Tasks struct{}

func NewTasks() *Tasks {
  return &Tasks{}
}

func (m *Tasks) AutoMigrate(db *gorm.DB) error {
  db.AutoMigrate(
    &tasks.Comic{},
  )
  tasks.NewComic().AutoMigrate(db)
  tasks.NewMedia().AutoMigrate(db)
  return nil
}
