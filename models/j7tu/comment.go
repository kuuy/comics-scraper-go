package j7tu

import (
  "time"
)

type Comment struct {
  ID            string    `gorm:"size:20;primaryKey"`
  SourceId      int64     `gorm:"not null;index"`
  CommentId     int64     `gorm:"not null;uniqueIndex"`
  ReplyId       int64     `gorm:"not null;index"`
  Uid           int64     `gorm:"not null"`
  Author        string    `gorm:"size:50;not null"`
  Content       string    `gorm:"size:5000;not null"`
  RepliesCount  int64     `gorm:"not null"`
  LikesCount    int64     `gorm:"not null"`
  DislikesCount int64     `gorm:"not null"`
  Status        int       `gorm:"not null;index"`
  PublishedAt   time.Time `gorm:"not null"`
  CreatedAt     time.Time `gorm:"not null"`
  UpdatedAt     time.Time `gorm:"not null"`
}

func (m *Comment) TableName() string {
  return "j7tu_comments"
}

type CommentPhoto struct {
  ID        string    `gorm:"size:20;primaryKey"`
  SourceId  int64     `gorm:"not null;uniqueIndex:unq_j7tu_comments_photos;index:idx_j7tu_source_status"`
  ReplyId   int64     `gorm:"not null;uniqueIndex:unq_j7tu_comments_photos;index"`
  PhotoId   int       `gorm:"not null;uniqueIndex:unq_j7tu_comments_photos"`
  Url       string    `gorm:"size:155;not null;"`
  UrlSha1   string    `gorm:"size:40;not null;index"`
  Status    int       `gorm:"not null;index;index:idx_j7tu_source_status"`
  CreatedAt time.Time `gorm:"not null"`
  UpdatedAt time.Time `gorm:"not null"`
}

func (m *CommentPhoto) TableName() string {
  return "j7tu_comments_photos"
}
