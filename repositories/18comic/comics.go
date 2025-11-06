package _8comic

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
  models "scraper.local/comics/models/18comic"
)

type ComicsRepository struct {
  Db   *gorm.DB
  Nats *nats.Conn
}

func (r *ComicsRepository) Count(conditions map[string]interface{}) int64 {
  var total int64
  query := r.Db.Model(&models.Comic{})
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2,3)")
  }
  query.Count(&total)
  return total
}

func (r *ComicsRepository) Listings(conditions map[string]interface{}, current int, pageSize int) []*models.Comic {
  var comics []*models.Comic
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
    "update_date",
  })
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2,3)")
  }
  query.Order("timestamp DESC")
  query.Offset((current - 1) * pageSize).Limit(pageSize).Find(&comics)
  return comics
}

func (r *ComicsRepository) Find(id string) (entity *models.Comic, err error) {
  err = r.Db.First(&entity, "id=?", id).Error
  return
}

func (r *ComicsRepository) Get(sourceID int64) (entity *models.Comic, err error) {
  err = r.Db.Where("source_id", sourceID).Take(&entity).Error
  return
}

func (r *ComicsRepository) GetByChapter(chapterID int64) (entity *models.Comic, err error) {
  var comicPhoto *models.ComicPhoto
  err = r.Db.Model(&models.ComicPhoto{}).Where("chapter_id", chapterID).Take(&comicPhoto).Error
  if err != nil {
    return
  }
  return r.Get(comicPhoto.SourceId)
}

func (r *ComicsRepository) FindPhoto(id string) (entity *models.ComicPhoto, err error) {
  err = r.Db.First(&entity, "id=?", id).Error
  return
}

func (r *ComicsRepository) GetPhotos(
  sourceId int64,
  status interface{},
) (photos []*models.ComicPhoto) {
  query := r.Db.Model(&models.ComicPhoto{})
  if sourceId > 0 {
    query.Where("source_id=?", sourceId)
  }
  if _, ok := status.(int); ok {
    query.Where("status", status.(int))
  } else if _, ok = status.([]int); ok {
    query.Where("status IN ?", status.([]int))
  }
  query.Find(&photos)
  return
}

func (r *ComicsRepository) CountChapterPhotos(sourceId int64, chapterId int64) int {
  var total int64
  r.Db.Model(&models.ComicPhoto{}).Where("source_id=? AND chapter_id=?", sourceId, chapterId).Count(&total)
  return int(total)
}

func (r *ComicsRepository) GetChapterPhoto(sourceId int64, chapterId int64, url string, urlSha1 string) (entity *models.ComicPhoto, err error) {
  err = r.Db.Where("url_sha1=? AND url=? AND source_id=? AND chapter_id=?", urlSha1, url, sourceId, chapterId).Take(&entity).Error
  return
}

func (r *ComicsRepository) ChapterPhotos(
  sourceId int64,
  chapterId int64,
  status interface{},
) (photos []*models.ComicPhoto) {
  query := r.Db.Where("source_id=? AND chapter_id=?", sourceId, chapterId)
  if _, ok := status.(int); ok {
    query.Where("status", status.(int))
  } else if _, ok = status.([]int); ok {
    query.Where("status IN ?", status.([]int))
  }
  query.Find(&photos)
  return
}

func (r *ComicsRepository) SavePhoto(sourceId int64, chapterId int64, photoId int, url string) (err error) {
  hash := sha1.Sum([]byte(url))
  urlSha1 := hex.EncodeToString(hash[:])

  var entity *models.ComicPhoto
  result := r.Db.Where("source_id=? AND chapter_id=? AND photo_id=?", sourceId, chapterId, photoId).Take(&entity)
  if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    entity = &models.ComicPhoto{
      ID:        xid.New().String(),
      SourceId:  sourceId,
      ChapterId: chapterId,
      PhotoId:   photoId,
      Url:       url,
      UrlSha1:   urlSha1,
      Status:    2,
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

func (r *ComicsRepository) RemovePhotos(sourceId int64, chapterId int64, photos []string) (err error) {
  var entity *models.ComicPhoto
  err = r.Db.Where("source_id=? AND chapter_id=? AND photo_id != -1 AND url NOT IN ?", sourceId, chapterId, photos).Delete(&entity).Error
  return
}

func (r *ComicsRepository) RemovePhoto(photo *models.ComicPhoto) (err error) {
  err = r.Db.Delete(&photo).Error
  return
}

func (r *ComicsRepository) UpdatesPhoto(sourceId int64, column string, value interface{}) (err error) {
  r.Db.Model(&models.ComicPhoto{}).Where("source_id=? AND status IN(2,22)", sourceId).Update(column, value)
  return nil
}

func (r *ComicsRepository) UpdatePhoto(photo *models.ComicPhoto, column string, value interface{}) (err error) {
  r.Db.Model(&photo).Update(column, value)
  return nil
}

func (r *ComicsRepository) Ranking(
  fields []string,
  conditions map[string]interface{},
  sortField string,
  sortType int,
  limit int,
) []*models.Comic {
  var comics []*models.Comic
  query := r.Db.Select(fields)
  if _, ok := conditions["status"].(int); ok {
    query.Where("status", conditions["status"].(int))
  } else if _, ok = conditions["status"].([]int); ok {
    query.Where("status", conditions["status"].([]int))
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
  var entity *models.Comic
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
  authors []string,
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
  entity := &models.Comic{
    ID:            id,
    SourceId:      sourceID,
    Area:          area,
    SubArea:       subArea,
    Title:         title,
    SubTitle:      subTitle,
    Cover:         cover,
    Authors:       authors,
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
    //r.Nats.Publish(config.NATS_18COMIC_COMICS_CREATE, data)
    //r.Nats.Flush()
  }
  return
}

func (r *ComicsRepository) Update(comic *models.Comic, column string, value interface{}) (err error) {
  r.Db.Model(&comic).Update(column, value)
  return nil
}

func (r *ComicsRepository) Updates(comic *models.Comic, values map[string]interface{}) (err error) {
  err = r.Db.Model(&comic).Updates(values).Error
  return
}
