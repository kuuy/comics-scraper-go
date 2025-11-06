package comics

import (
  "encoding/json"
  "errors"
  "fmt"
  "log"
  "net"
  "net/http"
  "net/url"
  "regexp"
  "slices"
  "strings"
  "time"

  "github.com/PuerkitoBio/goquery"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  models "scraper.local/comics/models/18comic"
  repositories "scraper.local/comics/repositories/18comic"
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

  src := fmt.Sprintf("https://18comic.vip/photo/%v/", chapterID)
  log.Println("request 18comic chapter", src)

  params := url.Values{}
  params.Add("url", src)
  params.Add("keyword", "禁漫天堂")

  url := common.GetEnvString("CF_BYPASS_URL")

  req, _ := http.NewRequest("GET", url, nil)
  req.URL.RawQuery = params.Encode()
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

  re := regexp.MustCompile(`cdn-msp[0-9]+`)

  var container *goquery.Selection
  var photos []string

  container = doc.Find("div.panel-body > div.thumb-overlay-albums").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container not exists")
    return
  }
  container.Find("img").Each(func(i int, s *goquery.Selection) {
    photo, exists := s.Attr("data-original")
    if exists {
      photo = common.StripQuery(photo)
      photo = re.ReplaceAllString(photo, "cdn-msp")
      if photo == "" || strings.HasPrefix(photo, "https://data/") {
        return
      }
      if !slices.Contains(photos, photo) {
        photos = append(photos, photo)
      }
    }
  })

  var comicData *repositories.ComicData
  buf, _ := comic.Data.MarshalJSON()
  json.Unmarshal(buf, &comicData)

  isScrapped := true
  for _, chapter := range comicData.Chapters {
    if chapter.ID == chapterID {
      if len(photos) > 0 {
        chapter.Count = len(photos)
        r.ComicsRepository.Updates(comic, map[string]interface{}{
          "data": common.JSONMap(comicData),
        })
        r.ComicsRepository.RemovePhotos(comic.SourceId, chapter.ID, photos)
        for i := 0; i < len(photos); i++ {
          r.ComicsRepository.SavePhoto(comic.SourceId, chapter.ID, i, photos[i])
        }
      } else {
        isScrapped = false
      }
    } else if chapter.Count == 0 {
      isScrapped = false
    } else if chapter.Count > 0 {
      if chapter.Count != r.ComicsRepository.CountChapterPhotos(comic.SourceId, chapter.ID) {
        isScrapped = false
      }
    }
  }

  if comic.Status == 1 && isScrapped {
    r.ComicsRepository.Update(comic, "status", 2)
  }

  return
}
