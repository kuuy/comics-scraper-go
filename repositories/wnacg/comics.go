package wnacg

import (
  "errors"
  "fmt"
  "time"

  "github.com/nats-io/nats.go"
  "github.com/rs/xid"
  "gorm.io/datatypes"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  "scraper.local/comics/models/wnacg"
)

type ComicsRepository struct {
  Db   *gorm.DB
  Nats *nats.Conn
}

func (r *ComicsRepository) Count(conditions map[string]interface{}) int64 {
  var total int64
  query := r.Db.Model(&wnacg.Comic{})
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2,3)")
  }
  query.Count(&total)
  return total
}

func (r *ComicsRepository) Listings(conditions map[string]interface{}, current int, pageSize int) []*wnacg.Comic {
  var comics []*wnacg.Comic
  query := r.Db.Select([]string{
    "id",
    "source_id",
    "title",
    "cover",
    "authors",
    "tags",
    "intro",
    "chapters",
    "add_date",
  })
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2,3)")
  }
  query.Order("timestamp desc")
  query.Offset((current - 1) * pageSize).Limit(pageSize).Find(&comics)
  return comics
}

func (r *ComicsRepository) Find(id string) (entity *wnacg.Comic, err error) {
  err = r.Db.First(&entity, "id=?", id).Error
  return
}

func (r *ComicsRepository) Get(sourceID int64) (entity *wnacg.Comic, err error) {
  err = r.Db.Where("source_id", sourceID).Take(&entity).Error
  return
}

func (r *ComicsRepository) Ranking(
  fields []string,
  conditions map[string]interface{},
  sortField string,
  sortType int,
  limit int,
) []*wnacg.Comic {
  var ok bool
  var comics []*wnacg.Comic
  query := r.Db.Select(fields)
  if _, ok = conditions["source_id"].(int64); ok {
    query.Where("source_id=?", conditions["source_id"].(int64))
  } else if _, ok = conditions["source_id"].([]int64); ok {
    query.Where("source_id IN ?", conditions["source_id"].([]int64))
  }
  if _, ok = conditions["status"].(int); ok {
    query.Where("status", conditions["status"].(int))
  } else if _, ok = conditions["status"].([]int); ok {
    query.Where("status IN ?", conditions["status"].([]int))
  } else {
    query.Where("status IN (1,2,3)")
  }
  if sortType == 1 {
    query.Order(fmt.Sprintf("%v ASC", sortField))
  } else if sortType == -1 {
    query.Order(fmt.Sprintf("%v DESC", sortField))
  }
  query.Limit(limit).Find(&comics)
  return comics
}

func (r *ComicsRepository) IsExists(sourceID int64) bool {
  var entity *wnacg.Comic
  result := r.Db.Where("source_id", sourceID).Take(&entity)
  if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    return false
  }
  return true
}

func (r *ComicsRepository) Create(
  sourceID int64,
  title string,
  subTitle string,
  cover string,
  author string,
  tags []string,
  intro string,
  chapters int,
  data *ComicData,
  addDate time.Time,
  isSerializing bool,
  status int,
) (id string, err error) {
  id = xid.New().String()
  entity := &wnacg.Comic{
    ID:            id,
    SourceId:      sourceID,
    Title:         title,
    SubTitle:      subTitle,
    Cover:         cover,
    Author:        author,
    Tags:          datatypes.NewJSONSlice(tags),
    Data:          common.JSONMap(&data),
    Intro:         intro,
    Chapters:      chapters,
    AddDate:       datatypes.Date(addDate),
    IsSerializing: isSerializing,
    Status:        status,
  }
  err = r.Db.Create(&entity).Error
  if err == nil {
    //data, _ := json.Marshal(map[string]interface{}{
    //  "id": id,
    //})
    //r.Nats.Publish(config.NATS_WNACG_COMICS_CREATE, data)
    //r.Nats.Flush()
  }
  return
}

func (r *ComicsRepository) Update(comic *wnacg.Comic, column string, value interface{}) (err error) {
  r.Db.Model(&comic).Update(column, value)
  return nil
}

func (r *ComicsRepository) Updates(comic *wnacg.Comic, values map[string]interface{}) (err error) {
  err = r.Db.Model(&comic).Updates(values).Error
  if err == nil {
    //data, _ := json.Marshal(map[string]interface{}{
    //  "id": comic.ID,
    //})
    //if status, ok := values["status"]; ok && status.(int) == 1 {
    //  r.Nats.Publish(config.NATS_WNACG_COMICS_CREATE, data)
    //  r.Nats.Flush()
    //}
  }
  return nil
}
