package comics

import (
  "encoding/json"
  "errors"
  "fmt"
  "io"
  "net"
  "net/http"
  "strings"
  "time"

  "github.com/PuerkitoBio/goquery"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  models "scraper.local/comics/models/18p"
  repositories "scraper.local/comics/repositories/18p"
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
    Timeout:   time.Duration(50) * time.Second,
  }

  url := fmt.Sprintf("https://18p.fun/ForInject/Chapter/?id=%v", chapterID)

  req, _ := http.NewRequest("GET", url, nil)
  resp, err := httpClient.Do(req)
  if err != nil {
    return
  }
  defer resp.Body.Close()

  if resp.StatusCode != http.StatusOK {
    body, _ := io.ReadAll(resp.Body)
    if strings.Contains(string(body), "<title>Sorry Something Error or Not Found</title>") {
      r.ComicsRepository.Update(comic, "status", 4)
    }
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

  var photos []string

  doc.Find("body > div > div > img").Each(func(i int, s *goquery.Selection) {
    photo, exists := s.Attr("data-src")
    if exists {
      photos = append(photos, common.StripQuery(photo))
    }
  })

  var comicData *repositories.ComicData
  buf, _ := comic.Data.MarshalJSON()
  json.Unmarshal(buf, &comicData)

  isScrapped := true
  for _, chapter := range comicData.Chapters {
    if chapter.ID == chapterID {
      chapter.Count = len(photos)
      chapter.Photos = photos
      r.ComicsRepository.Updates(comic, map[string]interface{}{
        "data": common.JSONMap(comicData),
      })
      for i := 0; i < len(photos); i++ {
        r.ComicsRepository.SavePhoto(comic.SourceId, chapter.ID, i+1, photos[i])
      }
    } else if len(chapter.Photos) == 0 {
      isScrapped = false
    }
  }

  if comic.Status == 12 && isScrapped {
    r.ComicsRepository.Update(comic, "status", 2)
  }

  return
}
