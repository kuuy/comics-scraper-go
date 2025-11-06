package j7tu

import (
  "crypto/sha1"
  "encoding/hex"
  "errors"
  "fmt"
  "time"

  "github.com/nats-io/nats.go"
  "github.com/rs/xid"
  "gorm.io/gorm"

  models "scraper.local/comics/models/j7tu"
)

type CommentsRepository struct {
  Db   *gorm.DB
  Nats *nats.Conn
}

func (r *CommentsRepository) Find(id string) (entity *models.Comment, err error) {
  err = r.Db.First(&entity, "id=?", id).Error
  return
}

func (r *CommentsRepository) Get(commentId int64) (entity *models.Comment, err error) {
  err = r.Db.Where("comment_id", commentId).Take(&entity).Error
  return
}

func (r *CommentsRepository) GetBySourceId(sourceId int64) (entity []*models.Comment, err error) {
  err = r.Db.Where("source_id=? AND reply_id = 0", sourceId).Order("published_at DESC").Find(&entity).Error
  return
}

func (r *CommentsRepository) GetReplies(commentId int64) (entity []*models.Comment, err error) {
  err = r.Db.Where("reply_id", commentId).Order("published_at DESC").Find(&entity).Error
  return
}

func (r *CommentsRepository) FindPhoto(id string) (entity *models.CommentPhoto, err error) {
  err = r.Db.First(&entity, "id=?", id).Error
  return
}

func (r *CommentsRepository) GetPhotos(sourceId int64, replyId int64) (entity []*models.CommentPhoto, err error) {
  err = r.Db.Where("source_id=? AND reply_id=? AND status < 100", sourceId, replyId).Find(&entity).Error
  return
}

func (r *CommentsRepository) SavePhoto(sourceId int64, replyId int64, photoId int, url string) (err error) {
  hash := sha1.Sum([]byte(url))
  urlSha1 := hex.EncodeToString(hash[:])

  var entity *models.CommentPhoto
  result := r.Db.Where("source_id=? AND reply_id=? AND photo_id=?", sourceId, replyId, photoId).Take(&entity)
  if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    entity = &models.CommentPhoto{
      ID:       xid.New().String(),
      SourceId: sourceId,
      ReplyId:  replyId,
      PhotoId:  photoId,
      Url:      url,
      UrlSha1:  urlSha1,
      Status:   2,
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

func (r *CommentsRepository) RankingPhotos(
  fields []string,
  conditions map[string]interface{},
  sortField string,
  sortType int,
  limit int,
) []*models.CommentPhoto {
  var photos []*models.CommentPhoto
  query := r.Db.Select(fields)
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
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
  query.Limit(limit).Find(&photos)
  return photos
}

func (r *CommentsRepository) RemovePhotos(sourceId int64, replyId int64) (err error) {
  var entity *models.CommentPhoto
  err = r.Db.Where("source_id=? AND reply_id=? AND photo_id != -1", sourceId, replyId).Delete(&entity).Error
  return
}

func (r *CommentsRepository) UpdatePhoto(photo *models.CommentPhoto, column string, value interface{}) (err error) {
  r.Db.Model(&photo).Update(column, value)
  return
}

func (r *CommentsRepository) RemovePhoto(photo *models.CommentPhoto) (err error) {
  err = r.Db.Delete(&photo).Error
  return
}

func (r *CommentsRepository) Ranking(
  fields []string,
  conditions map[string]interface{},
  sortField string,
  sortType int,
  limit int,
) []*models.Comment {
  var comments []*models.Comment
  query := r.Db.Select(fields)
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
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
  query.Limit(limit).Find(&comments)
  return comments
}

func (r *CommentsRepository) IsExists(commentId int64) bool {
  var entity *models.Comment
  result := r.Db.Where("comment_id", commentId).Take(&entity)
  if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    return false
  }
  return true
}

func (r *CommentsRepository) Create(
  sourceId int64,
  commentId int64,
  replyId int64,
  uid int64,
  author string,
  content string,
  repliesCount int64,
  likesCount int64,
  dislikesCount int64,
  publishedAt time.Time,
  status int,
) (id string, err error) {
  id = xid.New().String()
  entity := &models.Comment{
    ID:            id,
    SourceId:      sourceId,
    CommentId:     commentId,
    ReplyId:       replyId,
    Uid:           uid,
    Author:        author,
    Content:       content,
    RepliesCount:  repliesCount,
    LikesCount:    likesCount,
    DislikesCount: dislikesCount,
    PublishedAt:   publishedAt,
    Status:        status,
  }
  err = r.Db.Create(&entity).Error
  return
}

func (r *CommentsRepository) Update(comment *models.Comment, column string, value interface{}) (err error) {
  r.Db.Model(&comment).Update(column, value)
  return nil
}

func (r *CommentsRepository) Updates(comment *models.Comment, values map[string]interface{}) (err error) {
  err = r.Db.Model(&comment).Updates(values).Error
  return
}
