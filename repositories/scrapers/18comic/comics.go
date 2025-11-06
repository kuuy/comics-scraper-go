package _8comic

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "encoding/json"
  "errors"
  "fmt"
  "github.com/liuzl/gocc"
  "hash/crc32"
  "io"
  "log"
  "net"
  "net/http"
  "net/url"
  "os"
  "os/exec"
  "path"
  "regexp"
  "scraper.local/comics/config"
  "slices"
  "strconv"
  "strings"
  "time"

  "github.com/PuerkitoBio/goquery"
  "github.com/go-redis/redis/v8"
  "gorm.io/datatypes"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  models "scraper.local/comics/models/18comic"
  mediaModels "scraper.local/comics/models/18comic/media"
  comicsRepositories "scraper.local/comics/repositories/18comic"
  mediaRepositories "scraper.local/comics/repositories/18comic/media"
  mediaTasksRepositories "scraper.local/comics/repositories/scrapers/18comic/tasks/media"
)

type ComicsRepository struct {
  Db                    *gorm.DB
  Rdb                   *redis.Client
  Ctx                   context.Context
  PhotosRepository      *mediaRepositories.PhotosRepository
  ComicsRepository      *comicsRepositories.ComicsRepository
  PhotosTasksRepository *mediaTasksRepositories.PhotosRepository
}

func (r *ComicsRepository) Listings(current int) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
    DialContext:       (&net.Dialer{}).DialContext,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(50) * time.Second,
  }

  params := url.Values{}
  if current > 1 {
    params.Add("url", fmt.Sprintf("https://18comic.vip/albums?page=%v", current))
  } else {
    params.Add("url", "https://18comic.vip/albums")
  }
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

  re := regexp.MustCompile(`[0-9]+`)

  doc, err := goquery.NewDocumentFromReader(resp.Body)
  if err != nil {
    return
  }

  var container *goquery.Selection
  var section *goquery.Selection
  var subSection *goquery.Selection
  var matches []string

  container = doc.Find("div#wrapper > div.container").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container not exists")
    return
  }

  timestamp := time.Now()

  container.Find("div.row div.row > div.list-col").Each(func(i int, s *goquery.Selection) {
    section = s.Find("div.thumb-overlay-albums").Eq(0)
    if section.Nodes == nil {
      return
    }

    subSection = section.Find("a").Eq(0)
    if subSection.Nodes == nil {
      return
    }
    link, _ := subSection.Attr("href")
    matches = re.FindStringSubmatch(link)
    if len(matches) == 0 {
      return
    }
    id, _ := strconv.ParseInt(matches[0], 10, 64)

    subSection = section.Find("a > img").Eq(0)
    if subSection.Nodes == nil {
      return
    }
    title, _ := subSection.Attr("alt")
    cover, _ := subSection.Attr("data-original")
    cover = common.StripQuery(cover)

    subSection = section.Find("div.category-icon > div.label-category").Eq(0)
    if section.Nodes == nil {
      return
    }
    area := strings.TrimSpace(subSection.Text())
    subArea := ""
    subSection = section.Find("div.category-icon > div.label-sub").Eq(0)
    if section.Nodes != nil {
      subArea = strings.TrimSpace(subSection.Text())
    }

    var authors []string
    section = s.Find("div.title-truncate").Eq(1)
    if section.Nodes == nil {
      return
    }
    section.Find("a").Each(func(i int, s *goquery.Selection) {
      authors = append(authors, strings.TrimSpace(s.Text()))
    })

    var tags []string
    section = s.Find("div.title-truncate").Eq(0)
    if section.Nodes == nil {
      return
    }
    section.Find("a").Each(func(i int, s *goquery.Selection) {
      tags = append(tags, strings.TrimSpace(s.Text()))
    })

    comic, err := r.ComicsRepository.Get(id)
    if errors.Is(err, gorm.ErrRecordNotFound) {
      r.ComicsRepository.Create(
        id,
        area,
        subArea,
        title,
        "",
        cover,
        authors,
        tags,
        "",
        0,
        &comicsRepositories.ComicData{
          Chapters: []*comicsRepositories.ComicChapter{},
        },
        timestamp,
        timestamp,
        false,
        0,
      )
    } else {
      if comic.Status == 0 {
        r.ComicsRepository.Updates(comic, map[string]interface{}{
          "area":     area,
          "sub_area": subArea,
          "title":    title,
          "cover":    cover,
          "authors":  datatypes.NewJSONSlice(authors),
          "tags":     datatypes.NewJSONSlice(tags),
        })
      }
    }
  })

  return
}

func (r *ComicsRepository) Ranking(keyword string, current int) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
    DialContext:       (&net.Dialer{}).DialContext,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(50) * time.Second,
  }

  params := url.Values{}
  if keyword == "hanman" {
    if current > 1 {
      params.Add("url", fmt.Sprintf("https://18comic.vip/albums/hanman?page=%v", current))
    } else {
      params.Add("url", "https://18comic.vip/albums/hanman")
    }
  } else {
    if current > 1 {
      params.Add("url", fmt.Sprintf("https://18comic.vip/albums?o=mv&t=w&page=%v", current))
    } else {
      params.Add("url", "https://18comic.vip/albums?o=mv&t=w")
    }
  }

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

  re := regexp.MustCompile(`[0-9]+`)

  doc, err := goquery.NewDocumentFromReader(resp.Body)
  if err != nil {
    return
  }

  var container *goquery.Selection
  var section *goquery.Selection
  var subSection *goquery.Selection
  var matches []string

  container = doc.Find("div#wrapper > div.container").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container not exists")
    return
  }

  timestamp := time.Now()

  container.Find("div.row div.row > div.list-col").Each(func(i int, s *goquery.Selection) {
    section = s.Find("div.thumb-overlay-albums").Eq(0)
    if section.Nodes == nil {
      return
    }

    subSection = section.Find("a").Eq(0)
    if subSection.Nodes == nil {
      return
    }
    link, _ := subSection.Attr("href")
    matches = re.FindStringSubmatch(link)
    if len(matches) == 0 {
      return
    }
    id, _ := strconv.ParseInt(matches[0], 10, 64)

    subSection = section.Find("a > img").Eq(0)
    if subSection.Nodes == nil {
      return
    }
    title, _ := subSection.Attr("alt")
    cover, _ := subSection.Attr("data-original")
    cover = common.StripQuery(cover)

    subSection = section.Find("div.category-icon > div.label-category").Eq(0)
    if section.Nodes == nil {
      return
    }
    area := strings.TrimSpace(subSection.Text())
    subArea := ""
    subSection = section.Find("div.category-icon > div.label-sub").Eq(0)
    if section.Nodes != nil {
      subArea = strings.TrimSpace(subSection.Text())
    }

    var authors []string
    section = s.Find("div.title-truncate").Eq(1)
    if section.Nodes == nil {
      return
    }
    section.Find("a").Each(func(i int, s *goquery.Selection) {
      authors = append(authors, strings.TrimSpace(s.Text()))
    })

    var tags []string
    section = s.Find("div.title-truncate").Eq(0)
    if section.Nodes == nil {
      return
    }
    section.Find("a").Each(func(i int, s *goquery.Selection) {
      tags = append(tags, strings.TrimSpace(s.Text()))
    })

    comic, err := r.ComicsRepository.Get(id)
    if errors.Is(err, gorm.ErrRecordNotFound) {
      r.ComicsRepository.Create(
        id,
        area,
        subArea,
        title,
        "",
        cover,
        authors,
        tags,
        "",
        0,
        &comicsRepositories.ComicData{
          Chapters: []*comicsRepositories.ComicChapter{},
        },
        timestamp,
        timestamp,
        false,
        0,
      )
    } else {
      r.Rdb.SAdd(r.Ctx, config.REDIS_KEY_SCRAPRES_18COMIC_RANKING, id)
      if comic.Status == 0 {
        r.ComicsRepository.Updates(comic, map[string]interface{}{
          "area":     area,
          "sub_area": subArea,
          "title":    title,
          "cover":    cover,
          "authors":  datatypes.NewJSONSlice(authors),
          "tags":     datatypes.NewJSONSlice(tags),
        })
      }
    }
  })

  pagination := container.Find("ul.pagination").Eq(0)
  if pagination.Nodes != nil {
    nextLink := pagination.Find("a.prevnext").Eq(0)
    if nextLink.Nodes == nil {
      err = errors.New(fmt.Sprintf("last page [%v] reached", current))
    }
  }

  return
}

func (r *ComicsRepository) Detail(sourceId int64) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
    DialContext:       (&net.Dialer{}).DialContext,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(50) * time.Second,
  }

  params := url.Values{}
  params.Add("url", fmt.Sprintf("https://18comic.vip/album/%v/", sourceId))
  params.Add("keyword", "禁漫天堂")

  url := common.GetEnvString("CF_BYPASS_URL")

  req, _ := http.NewRequest("GET", url, nil)
  req.URL.RawQuery = params.Encode()
  resp, err := httpClient.Do(req)
  if err != nil {
    if errors.Is(err, io.EOF) {
      comic, err := r.ComicsRepository.Get(sourceId)
      if err == nil {
        r.ComicsRepository.Update(comic, "status", 4)
      }
    }
    return
  }
  defer resp.Body.Close()

  if resp.StatusCode != http.StatusOK {
    if resp.StatusCode == http.StatusNotFound {
      comic, err := r.ComicsRepository.Get(sourceId)
      if err == nil {
        r.ComicsRepository.Update(comic, "status", 4)
      }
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

  var container *goquery.Selection
  var section *goquery.Selection
  var subSection *goquery.Selection
  var lastSection *goquery.Selection
  var attribute string

  re := regexp.MustCompile(`\s+`)

  container = doc.Find("div#wrapper > div.container div.visible-lg").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container not exists")
    return
  }

  section = container.Find("div.panel-heading").Eq(0)
  if section.Nodes == nil {
    container = doc.Find("div#wrapper > div.container > div.row > div.col-md-12").Eq(0)
    if container.Nodes == nil {
      err = errors.New("container not exists")
      return
    }
    section = container.Find("h1#book-name").Eq(0)
    if section.Nodes == nil {
      err = errors.New("container title not exists")
      return
    }
  }
  title := strings.TrimSpace(section.Text())
  if title == "" {
    err = errors.New("empty title")
    return
  }
  log.Println("title", title)

  section = container.Find("div.panel-body > div.row").Eq(0)
  if section.Nodes == nil {
    return
  }
  subSection = section.Find("div#album_photo_cover > div.thumb-overlay img").Eq(0)
  if subSection.Nodes == nil {
    return
  }
  cover, _ := subSection.Attr("src")
  cover = common.StripQuery(cover)
  log.Println("cover", cover)

  subSection = section.Find("div.col-lg-7").Eq(0)
  if subSection.Nodes == nil {
    return
  }

  var authors []string
  var tags []string

  subSection.Find("div.tag-block").Each(func(i int, s *goquery.Selection) {
    item := strings.TrimSpace(s.Nodes[0].FirstChild.Data)
    if item == "" {
      node := s.Find("h2").Eq(0)
      if node.Nodes != nil {
        item = strings.TrimSpace(node.Text())
      }
    }
    if strings.HasPrefix(item, "標籤：") || strings.HasPrefix(item, "标签：") || strings.HasPrefix(item, "分类标签：") {
      s.Find("a").Each(func(i int, t *goquery.Selection) {
        tags = append(tags, strings.TrimSpace(t.Text()))
      })
    } else if strings.HasPrefix(item, "作者：") {
      s.Find("a").Each(func(i int, t *goquery.Selection) {
        authors = append(authors, strings.TrimSpace(t.Text()))
      })
    }
    return
  })

  log.Println("authors", authors)
  log.Println("tags", tags)

  photosCount := 0
  intro := ""
  var addDate time.Time
  var updateDate time.Time

  section.Find(".p-t-5").Each(func(i int, s *goquery.Selection) {
    item := strings.TrimSpace(s.Text())
    log.Println("item", item)

    if strings.HasPrefix(item, "敘述：") || strings.HasPrefix(item, "叙述：") {
      intro = strings.TrimSpace(s.Text())
      intro = strings.ReplaceAll(intro, "敘述：", "")
      intro = strings.ReplaceAll(intro, "叙述：", "")
    } else if strings.HasPrefix(item, "禁漫車：") {
    } else if strings.HasPrefix(item, "頁數：") || strings.HasPrefix(item, "页数：") {
      attribute = strings.ReplaceAll(item, "頁數：", "")
      attribute = strings.ReplaceAll(item, "页数：", "")
      attribute = re.ReplaceAllString(strings.TrimSpace(attribute), " ")
      photosCount, err = strconv.Atoi(attribute)
      if err != nil {
        return
      }
      log.Println("photo count", photosCount)
    } else if strings.Contains(item, "上架日期") {
      log.Println("上架日期", item)
      attribute = strings.ReplaceAll(item, "上架日期：", "")
      attribute = strings.ReplaceAll(item, "上架日期 : ", "")
      addDate, _ = time.Parse("2006-01-02", strings.TrimSpace(attribute))
      log.Println("add date", addDate)
    } else if strings.Contains(item, "更新日期") {
      attribute = strings.ReplaceAll(item, "更新日期：", "")
      attribute = strings.ReplaceAll(item, "更新日期 : ", "")
      updateDate, _ = time.Parse("2006-01-02", strings.TrimSpace(attribute))
      log.Println("update date", updateDate)
    } else {
      s.Find("span").Each(func(i int, t *goquery.Selection) {
        label := strings.TrimSpace(t.Text())
        log.Println("label", label)
        if strings.HasPrefix(label, "上架日期 :") {
          attribute = strings.ReplaceAll(label, "上架日期 :", "")
          addDate, _ = time.Parse("2006-01-02", strings.TrimSpace(attribute))
        } else if strings.HasPrefix(label, "更新日期 :") {
          attribute = strings.ReplaceAll(label, "更新日期 :", "")
          updateDate, _ = time.Parse("2006-01-02", strings.TrimSpace(attribute))
        }
      })
    }
    return
  })

  log.Println("intro", intro)
  log.Println("addDate", addDate, updateDate)

  var chapters []*comicsRepositories.ComicChapter

  container.Find("div.episode > ul > a").Each(func(i int, s *goquery.Selection) {
    chapter := &comicsRepositories.ComicChapter{}
    id, _ := s.Attr("data-album")
    chapter.ID, _ = strconv.ParseInt(id, 10, 64)
    lastSection = s.Find("li")
    if lastSection == nil {
      return
    }
    attribute = strings.ReplaceAll(lastSection.Nodes[0].FirstChild.Data, "\n", "")
    attribute = re.ReplaceAllString(strings.TrimSpace(attribute), " ")
    chapter.Title = strings.TrimSpace(attribute)
    chapters = append(chapters, chapter)
  })

  if chapters == nil {
    chapters = append(chapters, &comicsRepositories.ComicChapter{
      ID:    sourceId,
      Title: "第1話",
    })
  }

  status := 1

  comic, err := r.ComicsRepository.Get(sourceId)
  if errors.Is(err, gorm.ErrRecordNotFound) {
    r.ComicsRepository.Create(
      sourceId,
      "",
      "",
      title,
      "",
      cover,
      authors,
      tags,
      intro,
      len(chapters),
      &comicsRepositories.ComicData{
        Chapters: chapters,
      },
      addDate,
      updateDate,
      false,
      status,
    )
  } else {
    values := map[string]interface{}{
      "title":       title,
      "cover":       cover,
      "authors":     datatypes.NewJSONSlice(authors),
      "tags":        datatypes.NewJSONSlice(tags),
      "intro":       intro,
      "chapters":    len(chapters),
      "add_date":    datatypes.Date(addDate),
      "update_date": datatypes.Date(updateDate),
    }
    if comic.Status == 0 || comic.Status == 4 {
      values["status"] = 1
    }
    if comic.UpdateDate != datatypes.Date(updateDate) {
      for _, chapter := range chapters {
        chapter.Count = 0
      }
      values["data"] = common.JSONMap(&comicsRepositories.ComicData{
        Chapters: chapters,
      })
      values["status"] = 1
    }
    r.ComicsRepository.Updates(comic, values)
  }

  return
}

func (r *ComicsRepository) Repair(sourceId int64) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
    DialContext:       (&net.Dialer{}).DialContext,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(50) * time.Second,
  }

  params := url.Values{}
  params.Add("url", fmt.Sprintf("https://18comic.vip/album/%v/", sourceId))
  params.Add("keyword", "禁漫天堂")

  url := common.GetEnvString("CF_BYPASS_URL")

  req, _ := http.NewRequest("GET", url, nil)
  req.URL.RawQuery = params.Encode()
  resp, err := httpClient.Do(req)
  if err != nil {
    if errors.Is(err, io.EOF) {
      comic, err := r.ComicsRepository.Get(sourceId)
      if err == nil {
        r.ComicsRepository.Update(comic, "status", 4)
      }
    }
    return
  }
  defer resp.Body.Close()

  if resp.StatusCode != http.StatusOK {
    if resp.StatusCode == http.StatusNotFound {
      comic, err := r.ComicsRepository.Get(sourceId)
      if err == nil {
        r.ComicsRepository.Updates(comic, map[string]interface{}{
          "status": 4,
        })
      }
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

  var container *goquery.Selection
  var section *goquery.Selection
  var subSection *goquery.Selection
  var attribute string

  re := regexp.MustCompile(`\s+`)

  container = doc.Find("div#wrapper > div.container div.visible-lg").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container not exists")
    return
  }

  section = container.Find("div.panel-heading").Eq(0)
  if section.Nodes == nil {
    err = errors.New("container title not exists")
    return
  }
  title := strings.TrimSpace(section.Text())
  log.Println("title", title)

  section = container.Find("div.panel-body > div.row").Eq(0)
  if section.Nodes == nil {
    return
  }
  subSection = section.Find("div#album_photo_cover > div.thumb-overlay img").Eq(0)
  if subSection.Nodes == nil {
    return
  }
  cover, _ := subSection.Attr("src")
  cover = common.StripQuery(cover)
  log.Println("cover", cover)

  subSection = section.Find("div.col-lg-7 > div").Eq(0)
  if subSection.Nodes == nil {
    return
  }

  var authors []string
  var tags []string

  subSection.Find("div.tag-block").Each(func(i int, s *goquery.Selection) {
    item := strings.TrimSpace(s.Nodes[0].FirstChild.Data)
    if strings.HasPrefix(item, "標籤：") || strings.HasPrefix(item, "标签：") {
      s.Find("a").Each(func(i int, t *goquery.Selection) {
        tags = append(tags, strings.TrimSpace(t.Text()))
      })
    } else if strings.HasPrefix(item, "作者：") {
      s.Find("a").Each(func(i int, t *goquery.Selection) {
        authors = append(authors, strings.TrimSpace(t.Text()))
      })
    }
    return
  })

  log.Println("authors", authors)
  log.Println("tags", authors, tags)

  photosCount := 0
  intro := ""
  var addDate time.Time
  var updateDate time.Time

  subSection.Find("div.p-t-5").Each(func(i int, s *goquery.Selection) {
    item := strings.TrimSpace(s.Text())
    log.Println("item", item)

    if strings.HasPrefix(item, "敘述：") || strings.HasPrefix(item, "叙述：") {
      intro = strings.TrimSpace(s.Text())
      intro = strings.ReplaceAll(intro, "敘述：", "")
      intro = strings.ReplaceAll(intro, "叙述：", "")
    } else if strings.HasPrefix(item, "禁漫車：") {
    } else if strings.HasPrefix(item, "頁數：") || strings.HasPrefix(item, "页数：") {
      attribute = strings.ReplaceAll(item, "頁數：", "")
      attribute = strings.ReplaceAll(item, "页数：", "")
      attribute = re.ReplaceAllString(strings.TrimSpace(attribute), " ")
      photosCount, err = strconv.Atoi(attribute)
      if err != nil {
        return
      }
      log.Println("photo count", photosCount)
    } else {
      s.Find("span").Each(func(i int, t *goquery.Selection) {
        label := strings.TrimSpace(t.Text())
        log.Println("label", label)
        if strings.HasPrefix(label, "上架日期 :") {
          attribute = strings.ReplaceAll(label, "上架日期 :", "")
          addDate, _ = time.Parse("2006-01-02", strings.TrimSpace(attribute))
        } else if strings.HasPrefix(label, "更新日期 :") {
          attribute = strings.ReplaceAll(label, "更新日期 :", "")
          updateDate, _ = time.Parse("2006-01-02", strings.TrimSpace(attribute))
        }
      })
    }
    return
  })

  log.Println("intro", intro)
  log.Println("addDate", addDate, updateDate)

  comic, err := r.ComicsRepository.Get(sourceId)
  if errors.Is(err, gorm.ErrRecordNotFound) {
  } else {
    if len(comic.Tags) > 0 {
      return
    }
    values := map[string]interface{}{
      "tags": datatypes.NewJSONSlice(tags),
    }
    r.ComicsRepository.Updates(comic, values)
  }

  return
}

func (r *ComicsRepository) Package(comic *models.Comic) (err error) {
  log.Println("comic", comic.SourceId, comic.Chapters)
  t2s, err := gocc.New("t2s")
  if err != nil {
    return
  }

  packagepath := fmt.Sprintf("%v/18comic/%v", common.GetEnvString("SCRAPER_STORAGE_PATH"), comic.SourceId)

  err = os.MkdirAll(packagepath, os.ModePerm)
  if err != nil {
    return
  }

  if comic.Cover != "" {
    hash := sha1.Sum([]byte(comic.Cover))
    urlSha1 := hex.EncodeToString(hash[:])
    var photo *mediaModels.Photo
    photo, err = r.PhotosRepository.Get(comic.Cover, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.ComicsRepository.Update(comic, "status", 2)
      }
      log.Println("package comic cover error", comic.Cover)
      return
    }

    if photo.IsSynced != true {
      log.Println("waiting for photo syncing", photo.Url, photo.Node)
      return
    }
  }

  var comicData *comicsRepositories.ComicData
  buf, _ := comic.Data.MarshalJSON()
  json.Unmarshal(buf, &comicData)

  var comicPhotos []*models.ComicPhoto
  comicPhotos = r.ComicsRepository.GetPhotos(comic.SourceId, []int{2, 6})

  for _, comicPhoto := range comicPhotos {
    hash := sha1.Sum([]byte(comicPhoto.Url))
    urlSha1 := hex.EncodeToString(hash[:])
    var photo *mediaModels.Photo
    photo, err = r.PhotosRepository.Get(comicPhoto.Url, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.ComicsRepository.Update(comic, "status", 2)
      }
      log.Println("package chapter photo error", comic.SourceId, photo.Url)
      return
    }

    if photo.IsSynced != true {
      log.Println("waiting for photo syncing", photo.Url, photo.Node)
      return
    }
  }

  dst, err := os.Create(fmt.Sprintf("%s/detail.json", packagepath))
  if err != nil {
    return
  }
  defer dst.Close()

  var chapters []string
  for _, chapter := range comicData.Chapters {
    chapters = append(chapters, chapter.Title)
  }

  var tags []string
  for _, tag := range comic.Tags {
    out, _ := t2s.Convert(tag)
    if err == nil {
      if !slices.Contains(tags, out) {
        tags = append(tags, out)
      }
    }
  }

  detail := map[string]interface{}{
    "id":          comic.SourceId,
    "area":        comic.Area,
    "title":       comic.Title,
    "sub_title":   comic.SubTitle,
    "authors":     comic.Authors,
    "tags":        tags,
    "intro":       comic.Intro,
    "add_date":    time.Time(comic.AddDate).Format("2006-01-02"),
    "update_date": time.Time(comic.UpdateDate).Format("2006-01-02"),
    "chapters":    chapters,
  }
  content, _ := json.MarshalIndent(detail, "", " ")

  out, err := t2s.Convert(string(content))
  if err != nil {
    return
  }

  _, err = io.WriteString(dst, out)
  if err != nil {
    return
  }

  target := fmt.Sprintf("%v/18comic/%v", common.GetEnvString("S3FS_STORAGE_PATH"), comic.SourceId)
  if _, err = os.Stat(path.Join(target, "detail.json")); err == nil {
    log.Println("comic detail.json remove okay", comic.SourceId)
    os.Remove(path.Join(target, "detail.json"))
  }

  if comic.Status == 3 {
    r.ComicsRepository.Update(comic, "status", 5)
  }

  return
}

func (r *ComicsRepository) RePackage(comic *models.Comic) (err error) {
  log.Println("comic", comic.SourceId, comic.Chapters)
  t2s, err := gocc.New("t2s")
  if err != nil {
    return
  }

  packagepath := fmt.Sprintf("%v/18comic/%v", common.GetEnvString("SCRAPER_STORAGE_PATH"), comic.SourceId)

  err = os.MkdirAll(packagepath, os.ModePerm)
  if err != nil {
    return
  }

  var comicData *comicsRepositories.ComicData
  buf, _ := comic.Data.MarshalJSON()
  json.Unmarshal(buf, &comicData)

  dst, err := os.Create(fmt.Sprintf("%s/detail.json", packagepath))
  if err != nil {
    return
  }
  defer dst.Close()

  target := fmt.Sprintf("%v/18comic/%v", common.GetEnvString("S3FS_STORAGE_PATH"), comic.SourceId)

  isExists, _ := r.Rdb.SIsMember(r.Ctx, config.REDIS_KEY_SCRAPRES_18COMIC_PACKAGE, comic.SourceId).Result()
  isExists = true

  var chapters []string
  for i, chapter := range comicData.Chapters {
    if !isExists {
      dir := path.Join(target, fmt.Sprintf("%d", chapter.ID))
      dst := path.Join(target, fmt.Sprintf("%d", i+1))
      if _, err = os.Stat(dir); err == nil {
        log.Println("rename directory", dir, dst)
        err = os.Rename(dir, dst)
        if errors.Is(err, os.ErrExist) {
          log.Println("err", fmt.Sprintf("mv %s %s", dir, dst))
          cmd := exec.Command("mv", dir, dst)
          err := cmd.Run()
          if err != nil {
            log.Println("err", err)
          }
        }
      }
    }
    chapters = append(chapters, chapter.Title)
  }

  //r.Rdb.SAdd(r.Ctx, config.REDIS_KEY_SCRAPRES_18COMIC_PACKAGE, comic.SourceId)

  if comic.Status != 6 && comic.Status != 9 && comic.Status != 106 {
    return
  }

  var tags []string
  for _, tag := range comic.Tags {
    out, _ := t2s.Convert(tag)
    if err == nil {
      out = strings.TrimSpace(out)
      if out != "" && !slices.Contains(tags, out) {
        tags = append(tags, out)
      }
    }
  }

  detail := map[string]interface{}{
    "id":          comic.SourceId,
    "area":        comic.Area,
    "title":       comic.Title,
    "sub_title":   comic.SubTitle,
    "authors":     comic.Authors,
    "tags":        tags,
    "intro":       comic.Intro,
    "add_date":    time.Time(comic.AddDate).Format("2006-01-02"),
    "update_date": time.Time(comic.UpdateDate).Format("2006-01-02"),
    "chapters":    chapters,
  }
  content, _ := json.MarshalIndent(detail, "", " ")

  out, err := t2s.Convert(string(content))
  if err != nil {
    return
  }

  _, err = io.WriteString(dst, out)
  if err != nil {
    return
  }

  src := fmt.Sprintf("%v/18comic/%v", common.GetEnvString("SCRAPER_STORAGE_PATH"), comic.SourceId)
  if _, err = os.Stat(path.Join(target, "detail.json")); err == nil {
    log.Println("comic detail.json check okay", comic.SourceId)
    os.Remove(path.Join(target, "detail.json"))
  }

  err = common.Copy(path.Join(src, "detail.json"), path.Join(target, "detail.json"))
  if err == nil {
    log.Println("file copy finished", src, dst)
  }

  return
}

func (r *ComicsRepository) Clean(comic *models.Comic) (err error) {
  log.Println("comic", comic.SourceId)

  var comicData *comicsRepositories.ComicData
  buf, _ := comic.Data.MarshalJSON()
  json.Unmarshal(buf, &comicData)

  crc32q := crc32.MakeTable(0xD5828281)

  hash := sha1.Sum([]byte(comic.Cover))
  urlSha1 := hex.EncodeToString(hash[:])
  photo, err := r.PhotosRepository.Get(comic.Cover, urlSha1)
  if errors.Is(err, gorm.ErrRecordNotFound) {
    err = nil
  } else if err != nil {
    return
  } else {
    var chapters []string
    for _, chapter := range comicData.Chapters {
      chapters = append(chapters, chapter.Title)
    }

    c := crc32.Checksum([]byte(photo.Filehash), crc32q)
    localpath := fmt.Sprintf(
      "%s/photos/%d/%d/%s.%s",
      common.GetEnvString("SCRAPER_STORAGE_PATH"),
      c/233%50,
      c/89%50,
      photo.Filehash,
      photo.Extension,
    )
    if _, err = os.Stat(localpath); errors.Is(err, os.ErrNotExist) {
      err = nil
    } else {
      os.Remove(localpath)
      r.PhotosRepository.Delete(photo)
    }
  }

  return
}

func (r *ComicsRepository) Sync(comic *models.Comic) (err error) {
  src := fmt.Sprintf("%v/18comic/%v", common.GetEnvString("SCRAPER_STORAGE_PATH"), comic.SourceId)
  dst := fmt.Sprintf("%v/18comic/%v", common.GetEnvString("S3FS_STORAGE_PATH"), comic.SourceId)

  if _, err = os.Stat(src); err != nil {
    if err != nil {
      if errors.Is(err, os.ErrNotExist) {
        log.Println("comics package is empty", comic.SourceId)
        r.ComicsRepository.Update(comic, "status", 2)
      } else if strings.HasSuffix(err.Error(), "no such file or directory") {
        r.ComicsRepository.Update(comic, "status", 2)
      }
      return
    }
  }

  common.Rsync(src, dst)

  entries, err := os.ReadDir(src)
  if err != nil {
    log.Fatal(err)
  }

  if len(entries) == 0 {
    err = os.RemoveAll(src)
  }
  log.Println("src", src, dst, entries)

  return
}

func (r *ComicsRepository) Check(comic *models.Comic) (err error) {
  dst := fmt.Sprintf("%v/18comic/%v", common.GetEnvString("S3FS_STORAGE_PATH"), comic.SourceId)

  if _, err = os.Stat(path.Join(dst, "detail.json")); err == nil {
    log.Println("comic detail.json check okay", comic.SourceId)
  } else if errors.Is(err, os.ErrNotExist) {
    r.ComicsRepository.Update(comic, "status", 22)
    return
  }

  if comic.Cover != "" {
    hash := sha1.Sum([]byte(comic.Cover))
    urlSha1 := hex.EncodeToString(hash[:])
    var photo *mediaModels.Photo
    photo, err = r.PhotosRepository.Get(comic.Cover, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.ComicsRepository.Update(comic, "status", 22)
      }
      log.Println("package comics cover error", comic.Cover)
      return
    }
    var info os.FileInfo
    if info, err = os.Stat(path.Join(dst, fmt.Sprintf("cover.%s", photo.Extension))); err == nil {
      if info.Size() != photo.Size {
        err = errors.New(fmt.Sprintf("comic[%v] cover size not match", comic.SourceId))
        r.ComicsRepository.Update(comic, "status", 22)
        return
      }
      log.Println("comic cover check okay", comic.SourceId)
    } else if errors.Is(err, os.ErrNotExist) {
      r.ComicsRepository.Update(comic, "status", 22)
      return
    }
  }

  var comicData *comicsRepositories.ComicData
  buf, _ := comic.Data.MarshalJSON()
  json.Unmarshal(buf, &comicData)

  var comicPhotos []*models.ComicPhoto
  comicPhotos = r.ComicsRepository.GetPhotos(comic.SourceId, []int{2, 6})

  for _, comicPhoto := range comicPhotos {
    dst = path.Join(
      common.GetEnvString("S3FS_STORAGE_PATH"),
      "18comic",
      fmt.Sprintf("%v", comicPhoto.SourceId),
    )

    for i, chapter := range comicData.Chapters {
      if chapter.ID == comicPhoto.ChapterId {
        dir := path.Join(dst, fmt.Sprintf("%d", comicPhoto.ChapterId))
        dst = path.Join(dst, fmt.Sprintf("%d", i+1))
        if _, err = os.Stat(dir); err == nil {
          os.Rename(dir, dst)
        }
        break
      }
    }

    hash := sha1.Sum([]byte(comicPhoto.Url))
    urlSha1 := hex.EncodeToString(hash[:])
    var photo *mediaModels.Photo
    photo, err = r.PhotosRepository.Get(comicPhoto.Url, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.ComicsRepository.Update(comic, "status", 22)
      }
      log.Println("comic photo not exists", comicPhoto.SourceId, comicPhoto.ChapterId, comicPhoto.PhotoId)
      return
    }
    dstPath := path.Join(dst, fmt.Sprintf("pic_%v.%v", comicPhoto.PhotoId, photo.Extension))
    var info os.FileInfo
    if info, err = os.Stat(dstPath); err == nil {
      if info.Size() != photo.Size {
        err = errors.New(fmt.Sprintf("comic[%v] [%v-%v-%v] photo size not match", comic.SourceId, comicPhoto.SourceId, comicPhoto.ChapterId, comicPhoto.PhotoId))
        r.ComicsRepository.Update(comic, "status", 22)
        return
      }
      log.Println("comic photo check okay", comicPhoto.SourceId, comicPhoto.ChapterId, comicPhoto.PhotoId)
    } else if errors.Is(err, os.ErrNotExist) {
      log.Println("comic photo not exists", comicPhoto.SourceId, comicPhoto.ChapterId, comicPhoto.PhotoId)
      r.ComicsRepository.Update(comic, "status", 22)
      return
    }
    r.ComicsRepository.UpdatePhoto(comicPhoto, "status", 100+comic.Status)
  }

  r.ComicsRepository.Update(comic, "status", 100+comic.Status)

  return
}
