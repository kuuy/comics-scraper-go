package comics

import (
  "errors"
  "fmt"
  "net"
  "net/http"
  "strings"
  "time"

  "github.com/PuerkitoBio/goquery"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  repositories "scraper.local/comics/repositories/wnacg"
)

type ChaptersRepository struct {
  Db               *gorm.DB
  ComicsRepository *repositories.ComicsRepository
}

func (r *ChaptersRepository) Process(sourceId, chapterID int64) (photos []string, err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
    DialContext:       (&net.Dialer{}).DialContext,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(15) * time.Second,
  }

  url := fmt.Sprintf("https://www.wnacg.com/photos-index-page-%v-aid-%v.html", chapterID, sourceId)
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
  var section *goquery.Selection

  container = doc.Find("div.cc > div.grid").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container not exists")
    return
  }
  container.Find("ul.cc li").Each(func(i int, s *goquery.Selection) {
    section = s.Find("a > img").Eq(0)
    if section.Nodes == nil {
      return
    }
    photo, _ := section.Attr("src")
    photo = common.StripQuery(photo)
    photo = strings.ReplaceAll(photo, "////", "//")
    if strings.HasPrefix(photo, "//") {
      photo = fmt.Sprintf("https:%v", photo)
    }
    photos = append(photos, photo)
  })

  return
}
