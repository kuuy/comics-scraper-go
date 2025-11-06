package comics

import (
  "encoding/json"
  "errors"
  "fmt"
  "log"
  "net"
  "net/http"
  "time"

  "github.com/PuerkitoBio/goquery"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  models "scraper.local/comics/models/comicbox"
  repositories "scraper.local/comics/repositories/comicbox"
)

type ChaptersRepository struct {
  Db               *gorm.DB
  ComicsRepository *repositories.ComicsRepository
}

func (r *ChaptersRepository) Process(comic *models.Comic, chapterID int64) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
    DialContext:       (&net.Dialer{}).DialContext,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(15) * time.Second,
  }

  url := fmt.Sprintf("https://www.comicbox.xyz/chapter/%v/", chapterID)
  req, _ := http.NewRequest("GET", url, nil)
  resp, err := httpClient.Do(req)
  if err != nil {
    return
  }
  defer resp.Body.Close()

  if resp.StatusCode != http.StatusOK {
    err = errors.New(
      fmt.Sprintf(
        "request error: status[%s] code[%d]",
        resp.Status,
        resp.StatusCode,
      ),
    )
    return
  }

  doc, err := goquery.NewDocumentFromReader(resp.Body)
  if err != nil {
    return
  }

  var container *goquery.Selection
  var photos []string

  container = doc.Find("div.comicpage").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container not exists")
    return
  }
  container.Find("div.cropped").Each(func(i int, s *goquery.Selection) {
    photo, _ := s.Attr("data-src")
    photos = append(photos, photo)
  })

  var comicData *repositories.ComicData
  buf, _ := comic.Data.MarshalJSON()
  json.Unmarshal(buf, &comicData)

  isScrapped := true
  for _, chapter := range comicData.Chapters {
    if chapter.ID == chapterID {
      chapter.Photos = photos
      r.ComicsRepository.Updates(comic, map[string]interface{}{
        "data": common.JSONMap(comicData),
      })
    }
    if len(chapter.Photos) == 0 {
      isScrapped = false
      log.Println("chapter is empty", chapter.ID)
    }
  }

  if comic.Status == 1 && isScrapped {
    r.ComicsRepository.Updates(comic, map[string]interface{}{
      "status": 2,
    })
  }

  return
}
