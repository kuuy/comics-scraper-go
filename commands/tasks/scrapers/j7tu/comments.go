package j7tu

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "errors"
  "fmt"
  "log"
  "math/rand"
  "strconv"
  "strings"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  "scraper.local/comics/config"
  "scraper.local/comics/grpc/services"
  "scraper.local/comics/repositories"
  comicsRepositories "scraper.local/comics/repositories/j7tu"
  mediaRepositories "scraper.local/comics/repositories/j7tu/media"
  scrapersRepositories "scraper.local/comics/repositories/scrapers/j7tu"
  mediaScrapersRepositories "scraper.local/comics/repositories/scrapers/j7tu/media"
)

type CommentsHandler struct {
  Db                      *gorm.DB
  Rdb                     *redis.Client
  Ctx                     context.Context
  Nats                    *nats.Conn
  CommentsRepository      *comicsRepositories.CommentsRepository
  ComicsRepository        *comicsRepositories.ComicsRepository
  UsersRepository         *comicsRepositories.UsersRepository
  PhotosRepository        *mediaRepositories.PhotosRepository
  ScraperRepository       *scrapersRepositories.CommentsRepository
  PhotosScraperRepository *mediaScrapersRepositories.PhotosRepository
}

func NewCommentsCommand() *cli.Command {
  var h CommentsHandler
  return &cli.Command{
    Name:  "comments",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = CommentsHandler{
        Db:  common.NewDB(),
        Rdb: common.NewRedis(),
        Ctx: context.Background(),
      }
      h.CommentsRepository = &comicsRepositories.CommentsRepository{
        Db: h.Db,
      }
      h.ComicsRepository = &comicsRepositories.ComicsRepository{
        Db: h.Db,
      }
      h.UsersRepository = &comicsRepositories.UsersRepository{
        Db: h.Db,
      }
      h.PhotosRepository = &mediaRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.PhotosScraperRepository = &mediaScrapersRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.PhotosScraperRepository.BlobRepository = &repositories.BlobRepository{}
      h.PhotosScraperRepository.BlobRepository.Service = &services.Blob{
        Ctx: h.Ctx,
      }
      h.ScraperRepository = &scrapersRepositories.CommentsRepository{
        Db: h.Db,
      }
      h.ScraperRepository.CommentsRepository = h.CommentsRepository
      h.ScraperRepository.ComicsRepository = h.ComicsRepository
      h.ScraperRepository.UsersRepository = h.UsersRepository
      h.ScraperRepository.PhotosRepository = h.PhotosRepository
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "listings",
        Usage: "",
        Action: func(c *cli.Context) error {
          page, _ := strconv.Atoi(c.Args().Get(0))
          if page < 20 {
            page = 20
          }
          if err := h.Listings(page); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "replies",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Replies(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "download",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Download(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "package",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Package(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "check",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Check(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *CommentsHandler) Listings(page int) (err error) {
  log.Println(fmt.Sprintf("comics listings [%v] scrapping...", page))
  sourceIds := h.ScraperRepository.SourceIds(106)
  for _, sourceId := range sourceIds {
    ok, _ := h.Rdb.HExists(h.Ctx, "comics:comments:listings:j7tu", fmt.Sprint(sourceId)).Result()
    if ok {
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_J7TU_COMMENTS_LISTINGS, sourceId),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comment [%v] listings has been locked...", sourceId))
      continue
    }

    for i := 1; i <= 150; i++ {
      isEmtpy := false
      for {
        err = h.ScraperRepository.Listings(sourceId, 0, i)
        if err != nil {
          if strings.HasPrefix(err.Error(), "empty list") {
            isEmtpy = true
            break
          }
          log.Println("comments listings scraper failed", sourceId, i, err.Error())
          time.Sleep(time.Duration(5+rand.Intn(10)) * time.Second)
          continue
        }
        log.Println("comments listings scraper", sourceId)
        break
      }
      if isEmtpy {
        h.Rdb.HSet(h.Ctx, "comics:comments:listings:j7tu", sourceId, i)
        break
      }
    }

    mutex.Unlock()
  }
  return
}

func (h *CommentsHandler) Replies(limit int) (err error) {
  log.Println(fmt.Sprintf("comics replies [%v] scrapping...", limit))
  commentIds := h.ScraperRepository.Ids(1)
  for _, commentId := range commentIds {
    comment, err := h.CommentsRepository.Get(commentId)
    if err != nil {
      continue
    }
    if comment.RepliesCount == 0 {
      h.CommentsRepository.Update(comment, "status", 2)
      continue
    }
    if comment.Status != 1 {
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_J7TU_COMMENTS_REPLIES, comment.SourceId),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comment [%v] replies has been locked...", comment.SourceId))
      continue
    }

    sourceId := comment.SourceId
    for i := 1; i <= 150; i++ {
      isEmtpy := false
      for {
        err = h.ScraperRepository.Listings(sourceId, comment.CommentId, i)
        if err != nil {
          if strings.HasPrefix(err.Error(), "empty list") {
            isEmtpy = true
            break
          }
          log.Println("comments listings scraper failed", sourceId, i, err.Error())
          time.Sleep(time.Duration(5+rand.Intn(10)) * time.Second)
          continue
        }
        log.Println("comments listings scraper", sourceId, i)
        break
      }
      if isEmtpy {
        h.CommentsRepository.Update(comment, "status", 2)
        break
      }
    }

    mutex.Unlock()
  }
  return
}

func (h *CommentsHandler) Download(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers j7tu comments download [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 2,
  }
  users := h.UsersRepository.Ranking(
    []string{"id"},
    conditions,
    "",
    1,
    limit,
  )
  for _, user := range users {
    user, err = h.UsersRepository.Find(user.ID)
    if err != nil {
      continue
    }
    if user.Status != 2 {
      log.Println("comic can not download now", user.Uid, user.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_J7TU_COMMENTS_DOWNLOAD, user.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comics clean [%v] has been locked...", user.Uid))
      continue
    }

    if user.Avatar != "" {
      hash := sha1.Sum([]byte(user.Avatar))
      urlSha1 := hex.EncodeToString(hash[:])
      if !h.PhotosRepository.IsExists(user.Avatar, urlSha1) {
        err = h.PhotosScraperRepository.Download(user.Avatar, urlSha1)
        if err != nil {
          if strings.Contains(err.Error(), "403 Forbidden") {
            h.UsersRepository.Update(user, "status", 4)
            break
          } else if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
            h.UsersRepository.Update(user, "status", 4)
            break
          } else if strings.HasSuffix(err.Error(), "unknown format") {
            h.UsersRepository.Update(user, "status", 10)
            break
          } else {
            log.Println("photo download err", user.Avatar, err)
          }
        } else {
          h.UsersRepository.Update(user, "status", 3)
        }
      } else {
        h.UsersRepository.Update(user, "status", 3)
      }
    }

    log.Println("comments user avatar download finished", user.Uid)

    mutex.Unlock()
  }

  photos := h.CommentsRepository.RankingPhotos(
    []string{"id"},
    conditions,
    "",
    1,
    limit,
  )
  for _, photo := range photos {
    photo, err = h.CommentsRepository.FindPhoto(photo.ID)
    if err != nil {
      continue
    }
    if photo.Status != 2 {
      log.Println("comments photo can not download now", photo.SourceId, photo.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_J7TU_COMMENTS_DOWNLOAD, photo.UrlSha1),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comment download [%v] has been locked...", photo.UrlSha1))
      continue
    }

    hash := sha1.Sum([]byte(photo.Url))
    urlSha1 := hex.EncodeToString(hash[:])
    if !h.PhotosRepository.IsExists(photo.Url, urlSha1) {
      err = h.PhotosScraperRepository.Download(photo.Url, urlSha1)
      if err != nil {
        if strings.Contains(err.Error(), "403 Forbidden") {
          h.CommentsRepository.UpdatePhoto(photo, "status", 4)
          continue
        } else if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
          h.CommentsRepository.UpdatePhoto(photo, "status", 4)
          continue
        } else if strings.HasSuffix(err.Error(), "unknown format") {
          h.CommentsRepository.UpdatePhoto(photo, "status", 10)
          continue
        } else {
          log.Println("photo download err", photo.Url, err)
        }
      } else {
        h.CommentsRepository.UpdatePhoto(photo, "status", 3)
      }
    } else {
      h.CommentsRepository.UpdatePhoto(photo, "status", 3)
    }

    log.Println("comments photo download finished", photo.SourceId, photo.ReplyId, photo.PhotoId)

    mutex.Unlock()
  }

  return
}

func (h *CommentsHandler) Package(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers j7tu comments package [%v]...", limit))
  conditions := map[string]interface{}{
    "status": []int{9, 106},
  }
  comics := h.ComicsRepository.Ranking(
    []string{"id"},
    conditions,
    "",
    1,
    limit,
  )
  for _, comic := range comics {
    comic, err = h.ComicsRepository.Find(comic.ID)
    if err != nil {
      continue
    }
    if comic.Status != 9 && comic.Status != 106 {
      log.Println("comic comments can not package now", comic.SourceId, comic.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_J7TU_COMMENTS_PACKAGE, comic.SourceId),
    )
    if !mutex.Lock(15 * time.Minute) {
      err = errors.New(fmt.Sprintf("comics package [%v] has been locked...", comic.SourceId))
      continue
    }

    err = h.ScraperRepository.Package(comic)
    if err != nil {
      log.Println("err", err)
    }
    log.Println("comics package finished", comic.SourceId)

    mutex.Unlock()
  }

  return
}

func (h *CommentsHandler) Check(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers j7tu comments check [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 5,
  }
  users := h.UsersRepository.Ranking(
    []string{"id"},
    conditions,
    "",
    1,
    limit,
  )
  for _, user := range users {
    user, err = h.UsersRepository.Find(user.ID)
    if err != nil {
      continue
    }
    if user.Status != 5 {
      log.Println("comments user can not check now", user.Uid, user.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_J7TU_COMMENTS_CHECK, user.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comments user check [%v] has been locked...", user.Uid))
      continue
    }

    err = h.ScraperRepository.Check(user)
    if err == nil {
      log.Println("comments user check failed", user.Uid, err)
    }

    log.Println("comments user check finished", user.Uid)

    mutex.Unlock()
  }
  return
}
