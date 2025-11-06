package media

import (
  "time"
)

type Photo struct {
  ID         string    `gorm:"size:20;primaryKey"`
  Url        string    `gorm:"size:155;not null;"`
  UrlSha1    string    `gorm:"size:40;not null;index"`
  FailsCount int       `gorm:"not null"`
  Timestamp  int64     `gorm:"not null;index:idx_loveboy_tasks_media_photos,priority:2"`
  Status     int       `gorm:"not null;index:idx_loveboy_tasks_media_photos,priority:1"`
  CreatedAt  time.Time `gorm:"not null"`
  UpdatedAt  time.Time `gorm:"not null"`
}

func (m *Photo) TableName() string {
  return "loveboy_tasks_media_photos"
}
