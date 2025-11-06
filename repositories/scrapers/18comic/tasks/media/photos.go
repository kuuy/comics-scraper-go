package media

import (
  "crypto/sha1"
  "encoding/hex"
  "errors"
  "fmt"

  "github.com/rs/xid"
  "gorm.io/gorm"

  models "scraper.local/comics/models/18comic/tasks/media"
)

type PhotosRepository struct {
  Db *gorm.DB
}

func (r *PhotosRepository) Find(id string) (entity *models.Photo, err error) {
  err = r.Db.First(&entity, "id=?", id).Error
  return
}

func (r *PhotosRepository) Get(url string, urlSha1 string) (task *models.Photo, err error) {
  err = r.Db.Where("url_sha1=? AND url=?", urlSha1, url).Take(&task).Error
  return
}

func (r *PhotosRepository) Count(conditions map[string]interface{}) int64 {
  var total int64
  query := r.Db.Model(&models.Photo{})
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2)")
  }
  query.Count(&total)
  return total
}

func (r *PhotosRepository) Listings(conditions map[string]interface{}, current int, pageSize int) []*models.Photo {
  var tasks []*models.Photo
  query := r.Db.Select([]string{
    "id",
    "url",
    "url_sha1",
    "timestamp",
    "status",
    "created_at",
    "updated_at",
  })
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2)")
  }
  query.Order("created_at desc")
  query.Offset((current - 1) * pageSize).Limit(pageSize).Find(&tasks)
  return tasks
}

func (r *PhotosRepository) Ranking(
  fields []string,
  conditions map[string]interface{},
  sortField string,
  sortType int,
  limit int,
) []*models.Photo {
  var tasks []*models.Photo
  query := r.Db.Select(fields)
  if _, ok := conditions["url"].(string); ok {
    hash := sha1.Sum([]byte(conditions["url"].(string)))
    urlSha1 := hex.EncodeToString(hash[:])
    query.Where("url_sha1=? AND url=?", urlSha1, conditions["url"].(string))
  } else if _, ok = conditions["url"].([]string); ok {
    query.Scopes(func(tx *gorm.DB) *gorm.DB {
      for i, url := range conditions["url"].([]string) {
        hash := sha1.Sum([]byte(url))
        urlSha1 := hex.EncodeToString(hash[:])
        if i == 0 {
          tx.Where("url_sha1=? AND url=?", urlSha1, url)
        } else {
          tx.Or("url_sha1=? AND url=?", urlSha1, url)
        }
      }
      return tx
    })
  }
  if _, ok := conditions["timestamp"]; ok {
    if sortType == 1 {
      query.Where("timestamp>?", conditions["timestamp"].(int64))
    } else if sortType == -1 {
      query.Where("timestamp<?", conditions["timestamp"].(int64))
    }
  }
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status=1")
  }
  if sortType == 1 {
    query.Order(fmt.Sprintf("%v ASC", sortField))
  } else if sortType == -1 {
    query.Order(fmt.Sprintf("%v DESC", sortField))
  }
  query.Limit(limit).Find(&tasks)
  return tasks
}

func (r *PhotosRepository) Apply(url string, urlSha1 string) (err error) {
  var task models.Photo
  result := r.Db.Where("url_sha1=? AND url=?", urlSha1, url).Take(&task)
  if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    task = models.Photo{
      ID:      xid.New().String(),
      Url:     url,
      UrlSha1: urlSha1,
      Status:  1,
    }
    r.Db.Create(&task)
  } else {
    if task.Status != 1 && task.Status != 2 {
      r.Db.Model(&task).Update("status", 1)
    }
  }
  return
}

func (r *PhotosRepository) Update(task *models.Photo, column string, value interface{}) (err error) {
  r.Db.Model(&task).Update(column, value)
  return
}

func (r *PhotosRepository) Updates(task *models.Photo, values map[string]interface{}) (err error) {
  r.Db.Model(&task).Updates(values)
  return
}

func (r *PhotosRepository) Delete(id string) (err error) {
  r.Db.Delete(&models.Photo{ID: id})
  return
}

func (r *PhotosRepository) DeleteByUrl(url string, urlSha1 string) (err error) {
  r.Db.Where("url_sha1=? AND url=?", urlSha1, url).Delete(&models.Photo{})
  return
}
