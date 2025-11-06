package models

import (
  "gorm.io/gorm"
  "scraper.local/comics/models/j7tu"
)

type J7tu struct{}

func NewJ7tu() *J7tu {
  return &J7tu{}
}

func (m *J7tu) AutoMigrate(db *gorm.DB) error {
  db.AutoMigrate(
    &j7tu.Comic{},
    &j7tu.ComicPhoto{},
    &j7tu.Comment{},
    &j7tu.CommentPhoto{},
    &j7tu.User{},
  )
  j7tu.NewMedia().AutoMigrate(db)
  return nil
}
