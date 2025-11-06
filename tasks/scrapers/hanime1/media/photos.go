package media

import (
  "crypto/sha1"
  "encoding/hex"
  "errors"
  "gorm.io/gorm"
  "log"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/hibiken/asynq"

  "scraper.local/comics/common"
  "scraper.local/comics/config"
  jobs "scraper.local/comics/queue/asynq/jobs/scrapers/hanime1/media"
  mediaRepositories "scraper.local/comics/repositories/hanime1/media"
  repositories "scraper.local/comics/repositories/scrapers/hanime1/tasks/media"
)

type PhotosTask struct {
  Job              *jobs.Photos
  AnsqContext      *common.AnsqClientContext
  TasksRepository  *repositories.PhotosRepository
  PhotosRepository *mediaRepositories.PhotosRepository
}

func NewPhotosTask(ansqContext *common.AnsqClientContext) *PhotosTask {
  return &PhotosTask{
    AnsqContext: ansqContext,
    TasksRepository: &repositories.PhotosRepository{
      Db: ansqContext.Db,
    },
    PhotosRepository: &mediaRepositories.PhotosRepository{
      Db: ansqContext.Db,
    },
  }
}

func (t *PhotosTask) Process(limit int) (err error) {
  log.Println("tasks scrapers hanime1 media photos process")
  count, _ := t.AnsqContext.Rdb.ZCard(t.AnsqContext.Ctx, config.REDIS_KEY_SCRAPRES_HANIME1_MEDIA_PHOTOS).Result()
  conditions := map[string]interface{}{
    "status": 1,
  }
  if count >= config.SCRAPRES_HANIME1_MEDIA_PHOTOS_LIMIT {
    conditions["url"] = []string{}
    values, _ := t.AnsqContext.Rdb.ZRange(t.AnsqContext.Ctx, config.REDIS_KEY_SCRAPRES_HANIME1_MEDIA_PHOTOS, 0, -1).Result()
    for _, url := range values {
      hash := sha1.Sum([]byte(url))
      urlSha1 := hex.EncodeToString(hash[:])
      _, err = t.PhotosRepository.Get(url, urlSha1)
      if err == nil {
        task, _ := t.TasksRepository.Get(url, urlSha1)
        t.AnsqContext.Rdb.ZRem(t.AnsqContext.Ctx, config.REDIS_KEY_SCRAPRES_HANIME1_MEDIA_PHOTOS, url)
        t.TasksRepository.Delete(task.ID)
      }
      if errors.Is(err, gorm.ErrRecordNotFound) {
        conditions["url"] = append(conditions["url"].([]string), url)
      }
    }
  }
  tasks := t.TasksRepository.Ranking(
    []string{
      "id",
      "url",
      "url_sha1",
      "timestamp",
    },
    conditions,
    "timestamp",
    1,
    limit,
  )
  for _, task := range tasks {
    timestamp := time.Now().UnixMicro()

    score, _ := t.AnsqContext.Rdb.ZScore(t.AnsqContext.Ctx, config.REDIS_KEY_SCRAPRES_HANIME1_MEDIA_PHOTOS, task.ID).Result()
    if score == 0 && count < config.SCRAPRES_HANIME1_MEDIA_PHOTOS_LIMIT {
      t.AnsqContext.Rdb.ZAdd(
        t.AnsqContext.Ctx,
        config.REDIS_KEY_SCRAPRES_HANIME1_MEDIA_PHOTOS,
        &redis.Z{
          float64(timestamp),
          task.Url,
        },
      )
      count++
    }

    if timestamp-task.Timestamp < 30000000 {
      t.AnsqContext.Rdb.ZRem(t.AnsqContext.Ctx, config.REDIS_KEY_SCRAPRES_HANIME1_MEDIA_PHOTOS, task.Url)
      continue
    }

    if job, err := t.Job.Process(task.Url, task.UrlSha1); err == nil {
      t.AnsqContext.Conn.Enqueue(
        job,
        asynq.Queue(config.ASYNQ_QUEUE_SCRAPERS_HANIME1_MEDIA),
        asynq.MaxRetry(0),
        asynq.Timeout(5*time.Minute),
      )
    }

    t.TasksRepository.Update(task, "timestamp", timestamp)
  }
  return nil
}
