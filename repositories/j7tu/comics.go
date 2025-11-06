package j7tu

import (
  "crypto/sha1"
  "encoding/hex"
  "errors"
  "fmt"
  "time"

  "github.com/nats-io/nats.go"
  "github.com/rs/xid"
  "gorm.io/datatypes"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  "scraper.local/comics/models/j7tu"
)

type ComicsRepository struct {
  Db   *gorm.DB
  Nats *nats.Conn
}

func (r *ComicsRepository) Count(conditions map[string]interface{}) int64 {
  var total int64
  query := r.Db.Model(&j7tu.Comic{})
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2,3)")
  }
  query.Count(&total)
  return total
}

func (r *ComicsRepository) Listings(conditions map[string]interface{}, current int, pageSize int) []*j7tu.Comic {
  var comics []*j7tu.Comic
  query := r.Db.Select([]string{
    "id",
    "source_id",
    "title",
    "cover",
    "author",
    "intro",
    "chapters",
    "add_date",
    "update_date",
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

func (r *ComicsRepository) Find(id string) (entity *j7tu.Comic, err error) {
  err = r.Db.First(&entity, "id=?", id).Error
  return
}

func (r *ComicsRepository) Get(sourceID int64) (entity *j7tu.Comic, err error) {
  err = r.Db.Where("source_id", sourceID).Take(&entity).Error
  return
}

func (r *ComicsRepository) Ranking(
  fields []string,
  conditions map[string]interface{},
  sortField string,
  sortType int,
  limit int,
) []*j7tu.Comic {
  var comics []*j7tu.Comic
  query := r.Db.Select(fields)
  if _, ok := conditions["status"].(int); ok {
    query.Where("status", conditions["status"].(int))
  } else if _, ok = conditions["status"].([]int); ok {
    query.Where("status IN ?", conditions["status"].([]int))
  } else {
    query.Where("status IN (1,2,3)")
  }
  if sortField != "" {
    if sortType == 1 {
      query.Order(fmt.Sprintf("%v ASC", sortField))
    } else if sortType == -1 {
      query.Order(fmt.Sprintf("%v DESC", sortField))
    }
  }
  query.Limit(limit).Find(&comics)
  return comics
}

func (r *ComicsRepository) IsExists(sourceID int64) bool {
  var entity *j7tu.Comic
  result := r.Db.Where("source_id", sourceID).Take(&entity)
  if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    return false
  }
  return true
}

func (r *ComicsRepository) Create(
  sourceID int64,
  area string,
  subArea string,
  title string,
  subTitle string,
  cover string,
  author string,
  tags []string,
  intro string,
  chapters int,
  data *ComicData,
  addDate time.Time,
  updateDate time.Time,
  isSerializing bool,
  status int,
) (id string, err error) {
  id = xid.New().String()
  entity := &j7tu.Comic{
    ID:            id,
    SourceId:      sourceID,
    Area:          area,
    SubArea:       subArea,
    Title:         title,
    SubTitle:      subTitle,
    Cover:         cover,
    Author:        author,
    Tags:          datatypes.NewJSONSlice(tags),
    Data:          common.JSONMap(&data),
    Intro:         intro,
    Chapters:      chapters,
    AddDate:       datatypes.Date(addDate),
    UpdateDate:    datatypes.Date(updateDate),
    IsSerializing: isSerializing,
    Status:        status,
  }
  err = r.Db.Create(&entity).Error
  if err == nil {
    //data, _ := json.Marshal(map[string]interface{}{
    //  "id": id,
    //})
    //r.Nats.Publish(config.NATS_18P_COMICS_CREATE, data)
    //r.Nats.Flush()
  }
  return
}

func (r *ComicsRepository) Update(comic *j7tu.Comic, column string, value interface{}) (err error) {
  r.Db.Model(&comic).Update(column, value)
  return nil
}

func (r *ComicsRepository) Updates(comic *j7tu.Comic, values map[string]interface{}) (err error) {
  err = r.Db.Model(&comic).Updates(values).Error
  return
}

func (r *ComicsRepository) GetByCover(url string) (entity *j7tu.Comic, err error) {
  err = r.Db.Where("cover", url).Take(&entity).Error
  return
}

func (r *ComicsRepository) ChapterPhotos(sourceId int64, chapterId int64) []*j7tu.ComicPhoto {
  var photos []*j7tu.ComicPhoto
  r.Db.Where("source_id=? AND chapter_id=?", sourceId, chapterId).Find(&photos)
  return photos
}

func (r *ComicsRepository) RemovePhotos(sourceId int64, chapterId int64) (err error) {
  var entity *j7tu.ComicPhoto
  err = r.Db.Where("source_id=? AND chapter_id=? AND photo_id != -1", sourceId, chapterId).Delete(&entity).Error
  return
}

func (r *ComicsRepository) SavePhoto(sourceId int64, chapterId int64, photoId int, url string) (err error) {
  hash := sha1.Sum([]byte(url))
  urlSha1 := hex.EncodeToString(hash[:])

  var entity *j7tu.ComicPhoto
  result := r.Db.Where("source_id=? AND chapter_id=? AND photo_id=?", sourceId, chapterId, photoId).Take(&entity)
  if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    entity = &j7tu.ComicPhoto{
      ID:        xid.New().String(),
      SourceId:  sourceId,
      ChapterId: chapterId,
      PhotoId:   photoId,
      Url:       url,
      UrlSha1:   urlSha1,
    }
    r.Db.Create(&entity)
  } else {
    if entity.Url != url {
      r.Db.Model(&entity).Updates(map[string]interface{}{
        "url":      url,
        "url_sha1": urlSha1,
      })
    }
  }
  return
}

func (r *ComicsRepository) RemovePhoto(photo *j7tu.ComicPhoto) (err error) {
  err = r.Db.Delete(&photo).Error
  return
}

func (r *ComicsRepository) GetChapterPhoto(sourceId int64, chapterId int64, url string, urlSha1 string) (entity *j7tu.ComicPhoto, err error) {
  err = r.Db.Where("url_sha1=? AND url=? AND source_id=? AND chapter_id=?", urlSha1, url, sourceId, chapterId).Take(&entity).Error
  return
}

func (r *ComicsRepository) GetPhoto(url string, urlSha1 string) (entity *j7tu.ComicPhoto, err error) {
  err = r.Db.Where("url_sha1=? AND url=?", urlSha1, url).Take(&entity).Error
  return
}

func (r *ComicsRepository) GetPhotos(sourceId int64) (entity []*j7tu.ComicPhoto, err error) {
  err = r.Db.Where("source_id", sourceId).Find(&entity).Error
  return
}

func (r *ComicsRepository) GetPhotosByUrl(url string, urlSha1 string) (entity []*j7tu.ComicPhoto, err error) {
  err = r.Db.Where("url_sha1=? AND url=?", urlSha1, url).Find(&entity).Error
  return
}

func (r *ComicsRepository) CountPhoto(sourceId int64, chapterId int64) int {
  var total int64
  r.Db.Where("source_id=? AND chapter_id=?", sourceId, chapterId).Count(&total)
  return int(total)
}
