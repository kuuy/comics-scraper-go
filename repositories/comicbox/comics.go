package comicbox

import (
  "errors"
  "fmt"
  "time"

  "github.com/nats-io/nats.go"
  "github.com/rs/xid"
  "gorm.io/datatypes"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  "scraper.local/comics/models/comicbox"
)

type ComicsRepository struct {
  Db   *gorm.DB
  Nats *nats.Conn
}

func (r *ComicsRepository) Count(conditions map[string]interface{}) int64 {
  var total int64
  query := r.Db.Model(&comicbox.Comic{})
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2,3)")
  }
  query.Count(&total)
  return total
}

func (r *ComicsRepository) Listings(conditions map[string]interface{}, current int, pageSize int) []*comicbox.Comic {
  var comics []*comicbox.Comic
  query := r.Db.Select([]string{
    "id",
    "source_id",
    "title",
    "cover",
    "authors",
    "tags",
    "intro",
    "chapters",
    "add_time",
    "update_time",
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

func (r *ComicsRepository) Find(id string) (entity *comicbox.Comic, err error) {
  err = r.Db.First(&entity, "id=?", id).Error
  return
}

func (r *ComicsRepository) Get(sourceID int64) (entity *comicbox.Comic, err error) {
  err = r.Db.Where("source_id", sourceID).Take(&entity).Error
  return
}

func (r *ComicsRepository) Ranking(
  fields []string,
  conditions map[string]interface{},
  sortField string,
  sortType int,
  limit int,
) []*comicbox.Comic {
  var comics []*comicbox.Comic
  query := r.Db.Select(fields)
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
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
  var entity *comicbox.Comic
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
  updateDate time.Time,
  isSerializing bool,
  status int,
) (id string, err error) {
  id = xid.New().String()
  entity := &comicbox.Comic{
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
    UpdateDate:    datatypes.Date(updateDate),
    IsSerializing: isSerializing,
    Status:        status,
  }
  err = r.Db.Create(&entity).Error
  if err == nil {
    //data, _ := json.Marshal(map[string]interface{}{
    //  "id": id,
    //})
    //r.Nats.Publish(config.NATS_COMICBOX_COMICS_CREATE, data)
    //r.Nats.Flush()
  }
  return
}

func (r *ComicsRepository) Update(comic *comicbox.Comic, column string, value interface{}) (err error) {
  r.Db.Model(&comic).Update(column, value)
  return nil
}

func (r *ComicsRepository) Updates(comic *comicbox.Comic, values map[string]interface{}) (err error) {
  err = r.Db.Model(&comic).Updates(values).Error
  if err == nil {
    //data, _ := json.Marshal(map[string]interface{}{
    //  "id": comic.ID,
    //})
    //if status, ok := values["status"]; ok && status.(int) == 1 {
    //  r.Nats.Publish(config.NATS_COMICBOX_COMICS_CREATE, data)
    //  r.Nats.Flush()
    //}
  }
  return nil
}
