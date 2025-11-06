package comics

import (
  "context"
  "encoding/json"
  "fmt"
  "log"
  "strconv"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  "scraper.local/comics/config"
  scrapersRepositories "scraper.local/comics/repositories/scrapers/wnacg/comics"
  tasksRepositories "scraper.local/comics/repositories/scrapers/wnacg/tasks/comics"
  repositories "scraper.local/comics/repositories/wnacg"
)

type ChaptersHandler struct {
  Db                 *gorm.DB
  Rdb                *redis.Client
  Ctx                context.Context
  Nats               *nats.Conn
  ComicsRepository   *repositories.ComicsRepository
  ScrapersRepository *scrapersRepositories.ChaptersRepository
  TasksRepository    *tasksRepositories.ChaptersRepository
}

func NewChaptersCommand() *cli.Command {
  var h ChaptersHandler
  return &cli.Command{
    Name:  "chapters",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = ChaptersHandler{
        Db:   common.NewDB(),
        Rdb:  common.NewRedis(),
        Ctx:  context.Background(),
        Nats: common.NewNats(),
      }
      h.ComicsRepository = &repositories.ComicsRepository{
        Db: h.Db,
      }
      h.ScrapersRepository = &scrapersRepositories.ChaptersRepository{
        Db: h.Db,
      }
      h.ScrapersRepository.ComicsRepository = h.ComicsRepository
      h.TasksRepository = &tasksRepositories.ChaptersRepository{
        Db: h.Db,
      }
      return nil
    },
    Action: func(c *cli.Context) error {
      limit, _ := strconv.Atoi(c.Args().Get(0))
      if limit < 20 {
        limit = 20
      }
      if err := h.Process(limit); err != nil {
        return cli.Exit(err.Error(), 1)
      }
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "flush",
        Usage: "",
        Action: func(c *cli.Context) error {
          if err := h.Flush(); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "fix",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Fix(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *ChaptersHandler) Process(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers wnacg comics chapters scrapping [%v]...", limit))
  conditions := map[string]interface{}{}
  values, _ := h.Rdb.ZRange(h.Ctx, config.REDIS_KEY_SCRAPRES_WNACG_COMICS_CHAPTERS, 0, -1).Result()
  if len(values) > 0 {
    conditions["source_id"] = []int64{}
  } else {
    conditions["status"] = 1
  }
  for _, val := range values {
    sourceId, _ := strconv.ParseInt(val, 10, 64)
    conditions["source_id"] = append(conditions["source_id"].([]int64), sourceId)
  }
  log.Println("conditions", conditions)
  comics := h.ComicsRepository.Ranking(
    []string{
      "id",
      "source_id",
      "chapters",
      "data",
      "status",
    },
    conditions,
    "add_date",
    1,
    limit,
  )

  log.Println("comics", len(comics))

  for _, comic := range comics {
    log.Println("comic", comic.ID, comic.Status)
    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_WNACG_COMICS_CHAPTERS_PROCESS, comic.ID, 0),
    )
    if !mutex.Lock(3 * time.Hour) {
      continue
    }

    if comic.Status != 1 {
      h.Rdb.ZRem(h.Ctx, config.REDIS_KEY_SCRAPRES_WNACG_COMICS_CHAPTERS, comic.SourceId)
      h.TasksRepository.DeleteBySourceId(comic.SourceId)
      continue
    }

    var comicData *repositories.ComicData
    buf, _ := comic.Data.MarshalJSON()
    json.Unmarshal(buf, &comicData)

    var photos []string
    isScrapped := true
    for _, chapter := range comicData.Chapters {
      if chapter.ID == 1 {
        continue
      }
      if len(chapter.Photos) > 0 {
        continue
      }
      if task, err := h.TasksRepository.Get(comic.SourceId, chapter.ID); err == nil {
        if task.Status == 2 {
          photos = task.Photos
        } else {
          isScrapped = false
          log.Println("err", comic.SourceId, chapter.ID, task.Status)
          continue
        }
        chapter.Photos = photos
      } else {
        photos, err = h.ScrapersRepository.Process(comic.SourceId, chapter.ID)
        if err != nil {
          isScrapped = false
          log.Println("err", err)
          continue
        }
      }

      h.ComicsRepository.Updates(comic, map[string]interface{}{
        "data": common.JSONMap(comicData),
      })

      log.Println("task", comic.SourceId, chapter.ID)
    }

    if comic.Status == 1 && isScrapped {
      h.TasksRepository.DeleteBySourceId(comic.SourceId)
      h.ComicsRepository.Updates(comic, map[string]interface{}{
        "status": 2,
      })
    }

    mutex.Unlock()
  }

  return
}

func (h *ChaptersHandler) Flush() (err error) {
  log.Println("tasks scrapers wnacg comics chapters flushing...")
  conditions := map[string]interface{}{}
  values, _ := h.Rdb.ZRange(h.Ctx, config.REDIS_KEY_SCRAPRES_WNACG_COMICS_CHAPTERS, 0, -1).Result()
  if len(values) > 0 {
    conditions["source_id"] = []int64{}
  }
  for _, val := range values {
    sourceId, _ := strconv.ParseInt(val, 10, 64)
    conditions["source_id"] = append(conditions["source_id"].([]int64), sourceId)
  }
  log.Println("conditions", conditions)
  comics := h.ComicsRepository.Ranking(
    []string{
      "id",
      "source_id",
      "chapters",
      "data",
      "status",
    },
    conditions,
    "add_date",
    1,
    config.SCRAPRES_WNACG_COMICS_CHAPTERS_LIMIT,
  )

  log.Println("comics", len(comics))

  for _, comic := range comics {
    log.Println("comic", comic.ID, comic.Status)
    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_WNACG_COMICS_CHAPTERS_PROCESS, comic.ID, 0),
    )
    if !mutex.Lock(3 * time.Hour) {
      continue
    }

    if comic.Status != 1 {
      h.Rdb.ZRem(h.Ctx, config.REDIS_KEY_SCRAPRES_WNACG_COMICS_CHAPTERS, comic.SourceId)
      h.TasksRepository.DeleteBySourceId(comic.SourceId)
      continue
    }

    var comicData *repositories.ComicData
    buf, _ := comic.Data.MarshalJSON()
    json.Unmarshal(buf, &comicData)

    var photos []string
    isScrapped := true
    for _, chapter := range comicData.Chapters {
      if chapter.ID == 1 {
        continue
      }
      if len(chapter.Photos) > 0 {
        continue
      }
      if task, err := h.TasksRepository.Get(comic.SourceId, chapter.ID); err == nil {
        if task.Status == 2 {
          photos = task.Photos
        } else {
          isScrapped = false
          log.Println("task not finished", comic.SourceId, chapter.ID)
          continue
        }
        chapter.Photos = photos
      } else {
        isScrapped = false
        h.TasksRepository.Apply(comic.SourceId, chapter.ID)
        log.Println("task not exists", comic.SourceId, chapter.ID)
        continue
      }

      h.ComicsRepository.Updates(comic, map[string]interface{}{
        "data": common.JSONMap(comicData),
      })

      log.Println("task", comic.SourceId, chapter.ID)
    }

    if comic.Status == 1 && isScrapped {
      h.TasksRepository.DeleteBySourceId(comic.SourceId)
      h.ComicsRepository.Updates(comic, map[string]interface{}{
        "status": 2,
      })
    }

    mutex.Unlock()
  }

  return
}

func (h *ChaptersHandler) Fix(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers wnacg comics chapters fix [%v]...", limit))
  conditions := map[string]interface{}{
    "status": []int{2, 3, 5, 6},
  }
  comics := h.ComicsRepository.Ranking(
    []string{
      "id",
      "source_id",
      "chapters",
      "data",
      "status",
    },
    conditions,
    "add_date",
    1,
    limit,
  )
  for _, comic := range comics {
    var comicData *repositories.ComicData
    buf, _ := comic.Data.MarshalJSON()
    json.Unmarshal(buf, &comicData)

    if len(comicData.Chapters) != comic.Chapters {
      for i := len(comicData.Chapters) + 1; i <= comic.Chapters; i++ {
        log.Println("chapter lost", comic.SourceId, i)
        comicData.Chapters = append(comicData.Chapters, &repositories.ComicChapter{
          ID:     int64(i),
          Title:  "",
          Photos: []string{},
        })
      }
      h.ComicsRepository.Updates(comic, map[string]interface{}{
        "status": 1,
        "data":   common.JSONMap(&comicData),
      })
    }
  }

  return
}
