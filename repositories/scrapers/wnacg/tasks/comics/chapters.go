package comics

import (
  "errors"
  "fmt"

  "github.com/rs/xid"
  "gorm.io/gorm"

  models "scraper.local/comics/models/wnacg/tasks/comics"
)

type ChaptersRepository struct {
  Db *gorm.DB
}

func (r *ChaptersRepository) Find(id string) (entity *models.Chapter, err error) {
  err = r.Db.First(&entity, "id=?", id).Error
  return
}

func (r *ChaptersRepository) Get(sourceId int64, chapterId int64) (task *models.Chapter, err error) {
  err = r.Db.Where("source_id=? AND chapter_id=?", sourceId, chapterId).Take(&task).Error
  return
}

func (r *ChaptersRepository) Count(conditions map[string]interface{}) int64 {
  var total int64
  query := r.Db.Model(&models.Chapter{})
  if _, ok := conditions["source_id"].(int64); ok {
    query.Where("source_id=?", conditions["source_id"].(int64))
  } else if _, ok = conditions["source_id"].([]int64); ok {
    query.Where("source_id IN ?", conditions["source_id"].([]int64))
  }
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2)")
  }
  query.Count(&total)
  return total
}

func (r *ChaptersRepository) Listings(conditions map[string]interface{}, current int, pageSize int) []*models.Chapter {
  var tasks []*models.Chapter
  query := r.Db.Select([]string{
    "id",
    "source_id",
    "chapter_id",
    "timestamp",
    "status",
    "created_at",
    "updated_at",
  })
  if _, ok := conditions["source_id"].(int64); ok {
    query.Where("source_id=?", conditions["source_id"].(int64))
  } else if _, ok = conditions["source_id"].([]int64); ok {
    query.Where("source_id IN ?", conditions["source_id"].([]int64))
  }
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2)")
  }
  query.Order("created_at desc")
  query.Offset((current - 1) * pageSize).Limit(pageSize).Find(&tasks)
  return tasks
}

func (r *ChaptersRepository) Ranking(
  fields []string,
  conditions map[string]interface{},
  sortField string,
  sortType int,
  limit int,
) []*models.Chapter {
  var tasks []*models.Chapter
  query := r.Db.Select(fields)
  if _, ok := conditions["source_id"].(int64); ok {
    query.Where("source_id=?", conditions["source_id"].(int64))
  } else if _, ok = conditions["source_id"].([]int64); ok {
    query.Where("source_id IN ?", conditions["source_id"].([]int64))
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

func (r *ChaptersRepository) Apply(sourceId int64, chapterId int64) (err error) {
  var task models.Chapter
  result := r.Db.Where("source_id=? AND chapter_id=?", sourceId, chapterId).Take(&task)
  if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    task = models.Chapter{
      ID:        xid.New().String(),
      SourceId:  sourceId,
      ChapterId: chapterId,
      Photos:    []string{},
      Status:    1,
    }
    r.Db.Create(&task)
  } else {
    if task.Status != 1 && task.Status != 2 {
      r.Db.Model(&task).Update("status", 1)
    }
  }
  return
}

func (r *ChaptersRepository) Update(task *models.Chapter, column string, value interface{}) (err error) {
  r.Db.Model(&task).Update(column, value)
  return
}

func (r *ChaptersRepository) Updates(task *models.Chapter, values map[string]interface{}) (err error) {
  r.Db.Model(&task).Updates(values)
  return
}

func (r *ChaptersRepository) Delete(id string) (err error) {
  r.Db.Delete(&models.Chapter{ID: id})
  return
}

func (r *ChaptersRepository) DeleteBySourceId(sourceId int64) (err error) {
  r.Db.Where("source_id", sourceId).Delete(&models.Chapter{})
  return
}
