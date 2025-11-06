package comics

import (
  "log"
  "strconv"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/hibiken/asynq"

  "scraper.local/comics/common"
  "scraper.local/comics/config"
  jobs "scraper.local/comics/queue/asynq/jobs/scrapers/wnacg/comics"
  repositories "scraper.local/comics/repositories/scrapers/wnacg/tasks/comics"
)

type ChaptersTask struct {
  Job             *jobs.Chapters
  AnsqContext     *common.AnsqClientContext
  TasksRepository *repositories.ChaptersRepository
}

func NewChaptersTask(ansqContext *common.AnsqClientContext) *ChaptersTask {
  return &ChaptersTask{
    AnsqContext: ansqContext,
    TasksRepository: &repositories.ChaptersRepository{
      Db: ansqContext.Db,
    },
  }
}

func (t *ChaptersTask) Process(limit int) (err error) {
  log.Println("tasks scrapers wnacg comics chapters process")
  count, _ := t.AnsqContext.Rdb.ZCard(t.AnsqContext.Ctx, config.REDIS_KEY_SCRAPRES_WNACG_COMICS_CHAPTERS).Result()
  conditions := map[string]interface{}{
    "status": 1,
  }
  if count >= config.SCRAPRES_WNACG_COMICS_CHAPTERS_LIMIT {
    conditions["source_id"] = []int64{}
    values, _ := t.AnsqContext.Rdb.ZRange(t.AnsqContext.Ctx, config.REDIS_KEY_SCRAPRES_WNACG_COMICS_CHAPTERS, 0, -1).Result()
    for _, val := range values {
      sourceId, _ := strconv.ParseInt(val, 10, 64)
      conditions["source_id"] = append(conditions["source_id"].([]int64), sourceId)
    }
  }
  tasks := t.TasksRepository.Ranking(
    []string{
      "id",
      "source_id",
      "chapter_id",
      "timestamp",
    },
    conditions,
    "timestamp",
    1,
    limit,
  )
  for _, task := range tasks {
    timestamp := time.Now().UnixMicro()

    score, _ := t.AnsqContext.Rdb.ZScore(t.AnsqContext.Ctx, config.REDIS_KEY_SCRAPRES_WNACG_COMICS_CHAPTERS, task.ID).Result()
    if score == 0 && count < config.SCRAPRES_WNACG_COMICS_CHAPTERS_LIMIT {
      t.AnsqContext.Rdb.ZAdd(
        t.AnsqContext.Ctx,
        config.REDIS_KEY_SCRAPRES_WNACG_COMICS_CHAPTERS,
        &redis.Z{
          float64(timestamp),
          task.SourceId,
        },
      )
      count++
    }

    if timestamp-task.Timestamp < 30000000 {
      continue
    }

    if job, err := t.Job.Process(task.SourceId, task.ChapterId); err == nil {
      t.AnsqContext.Conn.Enqueue(
        job,
        asynq.Queue(config.ASYNQ_QUEUE_SCRAPERS_WNACG_COMICS),
        asynq.MaxRetry(0),
        asynq.Timeout(5*time.Minute),
      )
    }

    t.TasksRepository.Update(task, "timestamp", timestamp)
  }
  return
}
