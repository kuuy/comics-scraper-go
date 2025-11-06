package tasks

import (
  "time"
)

type Comic struct {
  ID         string    `gorm:"size:20;primaryKey"`
  SourceId   int64     `gorm:"not null;uniqueIndex"`
  FailsCount int       `gorm:"not null"`
  Timestamp  int64     `gorm:"not null;index:idx_hanime1_tasks_comics,priority:3"`
  Status     int       `gorm:"not null;index:idx_hanime1_tasks_comics,priority:2"`
  CreatedAt  time.Time `gorm:"not null"`
  UpdatedAt  time.Time `gorm:"not null"`
}

func (m *Comic) TableName() string {
  return "hanime1_tasks_comics"
}

func NewComic() *Comic {
  return &Comic{}
}
