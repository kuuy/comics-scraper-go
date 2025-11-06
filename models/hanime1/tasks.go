package hanime1

import (
  "gorm.io/gorm"
  "scraper.local/comics/models/hanime1/tasks"
)

type Tasks struct{}

func NewTasks() *Tasks {
  return &Tasks{}
}

func (m *Tasks) AutoMigrate(db *gorm.DB) error {
  db.AutoMigrate(
    &tasks.Comic{},
  )
  tasks.NewMedia().AutoMigrate(db)
  return nil
}
