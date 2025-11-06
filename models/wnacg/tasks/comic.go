package tasks

import (
  "gorm.io/gorm"
  "scraper.local/comics/models/wnacg/tasks/comics"
  "time"
)

type Comic struct {
  ID         string    `gorm:"size:20;primaryKey"`
  SourceId   int64     `gorm:"not null;uniqueIndex"`
  FailsCount int       `gorm:"not null"`
  Timestamp  int64     `gorm:"not null;index:idx_wnacg_tasks_comics,priority:3"`
  Status     int       `gorm:"not null;index:idx_wnacg_tasks_comics,priority:2"`
  CreatedAt  time.Time `gorm:"not null"`
  UpdatedAt  time.Time `gorm:"not null"`
}

func (m *Comic) TableName() string {
  return "wnacg_tasks_comics"
}

func NewComic() *Comic {
  return &Comic{}
}

func (m *Comic) AutoMigrate(db *gorm.DB) error {
  db.AutoMigrate(
    &comics.Chapter{},
  )
  return nil
}
