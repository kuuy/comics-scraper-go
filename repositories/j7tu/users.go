package j7tu

import (
  "errors"
  "fmt"

  "github.com/rs/xid"
  "gorm.io/gorm"

  "scraper.local/comics/models/j7tu"
)

type UsersRepository struct {
  Db *gorm.DB
}

func (r *UsersRepository) Find(id string) (entity *j7tu.User, err error) {
  err = r.Db.First(&entity, "id=?", id).Error
  return
}

func (r *UsersRepository) Get(uid int64) (entity *j7tu.User, err error) {
  err = r.Db.Where("uid", uid).Take(&entity).Error
  return
}

func (r *UsersRepository) GetByNickname(nickname string) (entity *j7tu.User, err error) {
  err = r.Db.Where("nickname", nickname).Take(&entity).Error
  return
}

func (r *UsersRepository) LastUid() (uid int64, err error) {
  err = r.Db.Model(&j7tu.User{}).Select("uid").Order("uid DESC").Take(&uid).Error
  return
}

func (r *UsersRepository) IsExists(uid int64) bool {
  var entity *j7tu.User
  result := r.Db.Where("uid", uid).Take(&entity)
  if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    return false
  }
  return true
}

func (r *UsersRepository) Ranking(
  fields []string,
  conditions map[string]interface{},
  sortField string,
  sortType int,
  limit int,
) []*j7tu.User {
  var users []*j7tu.User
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
  query.Limit(limit).Find(&users)
  return users
}

func (r *UsersRepository) Create(
  uid int64,
  nickname string,
  avatar string,
  status int,
) (id string, err error) {
  id = xid.New().String()
  entity := &j7tu.User{
    ID:       id,
    Uid:      uid,
    Nickname: nickname,
    Avatar:   avatar,
    Status:   status,
  }
  err = r.Db.Create(&entity).Error
  return
}

func (r *UsersRepository) Update(user *j7tu.User, column string, value interface{}) (err error) {
  r.Db.Model(&user).Update(column, value)
  return nil
}

func (r *UsersRepository) Updates(user *j7tu.User, values map[string]interface{}) (err error) {
  err = r.Db.Model(&user).Updates(values).Error
  return
}
