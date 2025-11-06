package _8comic

import (
  "gorm.io/datatypes"
  "time"
)

type Comic struct {
  ID            string                      `gorm:"size:20;primaryKey"`
  SourceId      int64                       `gorm:"not null;uniqueIndex"`
  Area          string                      `gorm:"size:50;not null"`
  SubArea       string                      `gorm:"size:50;not null"`
  Title         string                      `gorm:"size:255;not null"`
  SubTitle      string                      `gorm:"size:155;not null"`
  Cover         string                      `gorm:"size:255;not null"`
  Authors       datatypes.JSONSlice[string] `gorm:"not null"`
  Tags          datatypes.JSONSlice[string] `gorm:"not null"`
  Data          datatypes.JSONMap           `gorm:"not null"`
  Intro         string                      `gorm:"size:5000;not null"`
  Chapters      int                         `gorm:"not null"`
  ViewsCount    int                         `gorm:"not null"`
  RepliesCount  int                         `gorm:"not null"`
  AddDate       datatypes.Date              `gorm:"not null"`
  UpdateDate    datatypes.Date              `gorm:"not null;index:idx_18comic_comics,priority:1"`
  IsSerializing bool                        `gorm:"not null"`
  Status        int                         `gorm:"not null;index:idx_18comic_comics,priority:2"`
  CreatedAt     time.Time                   `gorm:"not null"`
  UpdatedAt     time.Time                   `gorm:"not null"`
}

func (m *Comic) TableName() string {
  return "18comic_comics"
}

type ComicPhoto struct {
  ID        string    `gorm:"size:20;primaryKey"`
  SourceId  int64     `gorm:"not null;uniqueIndex:unq_18comic_comics_photos;index:idx_18comic_source_status"`
  ChapterId int64     `gorm:"not null;uniqueIndex:unq_18comic_comics_photos;index"`
  PhotoId   int       `gorm:"not null;uniqueIndex:unq_18comic_comics_photos"`
  Url       string    `gorm:"size:155;not null;"`
  UrlSha1   string    `gorm:"size:40;not null;index"`
  Status    int       `gorm:"not null;index;index:idx_18comic_source_status"`
  CreatedAt time.Time `gorm:"not null"`
  UpdatedAt time.Time `gorm:"not null"`
}

func (m *ComicPhoto) TableName() string {
  return "18comic_comics_photos"
}
