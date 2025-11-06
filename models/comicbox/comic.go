package comicbox

import (
  "gorm.io/datatypes"
  "time"
)

type Comic struct {
  ID            string                      `gorm:"size:20;primaryKey"`
  SourceId      int64                       `gorm:"not null;uniqueIndex"`
  Area          string                      `gorm:"size:50;not null"`
  Title         string                      `gorm:"size:155;not null"`
  SubTitle      string                      `gorm:"size:155;not null"`
  Cover         string                      `gorm:"size:255;not null"`
  Author        string                      `gorm:"size:155;not null"`
  Tags          datatypes.JSONSlice[string] `gorm:"not null"`
  Data          datatypes.JSONMap           `gorm:"not null"`
  Intro         string                      `gorm:"size:5000;not null"`
  Chapters      int                         `gorm:"not null"`
  ViewsCount    int                         `gorm:"not null"`
  RepliesCount  int                         `gorm:"not null"`
  UpdateDate    datatypes.Date              `gorm:"not null;index:idx_comicbox_comics,priority:1"`
  IsSerializing bool                        `gorm:"not null"`
  Status        int                         `gorm:"not null;index:idx_comicbox_comics,priority:2"`
  CreatedAt     time.Time                   `gorm:"not null"`
  UpdatedAt     time.Time                   `gorm:"not null"`
}

func (m *Comic) TableName() string {
  return "comicbox_comics"
}
