package _8comic

import (
  "gorm.io/gorm"
  "scraper.local/comics/models/18comic/tasks"
)

type Tasks struct{}

func NewTasks() *Tasks {
  return &Tasks{}
}

func (m *Tasks) AutoMigrate(db *gorm.DB) error {
  tasks.NewMedia().AutoMigrate(db)
  return nil
}
