package comics

import (
  "gorm.io/datatypes"
  "time"
)

type Chapter struct {
  ID         string                      `gorm:"size:20;primaryKey"`
  SourceId   int64                       `gorm:"not null;uniqueIndex:unq_wnacg_tasks_comics_chapters"`
  ChapterId  int64                       `gorm:"not null;uniqueIndex:unq_wnacg_tasks_comics_chapters"`
  Photos     datatypes.JSONSlice[string] `gorm:"not null"`
  FailsCount int                         `gorm:"not null"`
  Timestamp  int64                       `gorm:"not null;index:idx_wnacg_tasks_comics_chapters,priority:2"`
  Status     int                         `gorm:"not null;index:idx_wnacg_tasks_comics_chapters,priority:1"`
  CreatedAt  time.Time                   `gorm:"not null"`
  UpdatedAt  time.Time                   `gorm:"not null"`
}

func (m *Chapter) TableName() string {
  return "wnacg_tasks_comics_chapters"
}
