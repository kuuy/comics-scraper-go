package j7tu

import (
  "time"
)

type User struct {
  ID        string    `gorm:"size:20;primaryKey"`
  Uid       int64     `gorm:"not null;uniqueIndex"`
  Nickname  string    `gorm:"size:50;not null;index"`
  Avatar    string    `gorm:"size:255;not null"`
  Status    int       `gorm:"not null;index"`
  CreatedAt time.Time `gorm:"not null"`
  UpdatedAt time.Time `gorm:"not null"`
}

func (m *User) TableName() string {
  return "j7tu_users"
}
