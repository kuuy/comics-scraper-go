package _8p

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "encoding/json"
  "errors"
  "fmt"
  "hash/crc32"
  "io"
  "log"
  "net"
  "net/http"
  "os"
  "path"
  "regexp"
  "strconv"
  "strings"
  "time"

  "github.com/PuerkitoBio/goquery"
  "github.com/go-redis/redis/v8"
  "gorm.io/datatypes"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  "scraper.local/comics/config"
  models "scraper.local/comics/models/18p"
  mediaModels "scraper.local/comics/models/18p/media"
  comicsRepositories "scraper.local/comics/repositories/18p"
  mediaRepositories "scraper.local/comics/repositories/18p/media"
  mediaScrapersRepositories "scraper.local/comics/repositories/scrapers/18p/media"
)

type ComicsRepository struct {
  Db                       *gorm.DB
  Rdb                      *redis.Client
  Ctx                      context.Context
  PhotosRepository         *mediaRepositories.PhotosRepository
  ComicsRepository         *comicsRepositories.ComicsRepository
  PhotosScrapersRepository *mediaScrapersRepositories.PhotosRepository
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

  url := fmt.Sprintf("https://18p.fun/library/?pi=%v", current)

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

  re := regexp.MustCompile(`[0-9]+`)

  doc, err := goquery.NewDocumentFromReader(resp.Body)
  if err != nil {
    return
  }

  var container *goquery.Selection
  var section *goquery.Selection
  var subSection *goquery.Selection
  var matches []string

  container = doc.Find("div#itemlist").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container not exists")
    return
  }

  timestamp := time.Now()

  container.Find("ul.vlist > li").Each(func(i int, s *goquery.Selection) {
    section = s.Find("a").Eq(0)
    if section.Nodes == nil {
      return
    }

    link, _ := section.Attr("href")
    matches = re.FindStringSubmatch(link)
    if len(matches) == 0 {
      return
    }
    id, _ := strconv.ParseInt(matches[0], 10, 64)

    subSection = section.Find("h2.name").Eq(0)
    if subSection.Nodes == nil {
      return
    }
    title := strings.TrimSpace(subSection.Text())

    subSection = section.Find("div.imgbox > img").Eq(0)
    if subSection.Nodes == nil {
      return
    }
    cover, _ := subSection.Attr("data-src")
    cover = common.StripQuery(cover)
    cover = strings.ReplaceAll(cover, "////", "//")
    if strings.HasPrefix(cover, "//") {
      cover = fmt.Sprintf("https:%v", cover)
    }

    comic, err := r.ComicsRepository.Get(id)
    if errors.Is(err, gorm.ErrRecordNotFound) {
      r.ComicsRepository.Create(
        id,
        "",
        "",
        title,
        "",
        cover,
        "",
        []string{},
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
          "title": title,
          "cover": cover,
        })
      }
    }
  })

  return
}

func (r *ComicsRepository) Detail(sourceID int64) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
    DialContext:       (&net.Dialer{}).DialContext,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(50) * time.Second,
  }

  url := fmt.Sprintf("https://18p.fun/book/%v", sourceID)

  req, _ := http.NewRequest("GET", url, nil)
  resp, err := httpClient.Do(req)
  if err != nil {
    return
  }
  defer resp.Body.Close()

  if resp.StatusCode != http.StatusOK {
    if resp.StatusCode == http.StatusNotFound {
      comic, err := r.ComicsRepository.Get(sourceID)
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

  re := regexp.MustCompile(`[0-9]+`)

  container = doc.Find("div.pagebody").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container not exists")
    return
  }

  section = container.Find("div.bookbox > div.bookinfo").Eq(0)
  if section.Nodes == nil {
    err = errors.New(fmt.Sprintf("[%d] section bookinfo not exists", sourceID))
    return
  }

  subSection = section.Find("h2.title > b").Eq(0)
  if subSection.Nodes == nil {
    err = errors.New("container title not exists")
    return
  }
  title := strings.TrimSpace(subSection.Text())
  log.Println("title", title)

  tags := []string{}
  section.Find("h2.title > span").Each(func(i int, s *goquery.Selection) {
    tags = append(tags, strings.TrimSpace(s.Text()))
  })
  log.Println("tags", tags)

  subSection = section.Find("div.cover > img").Eq(0)
  if subSection.Nodes == nil {
    return
  }
  cover, _ := subSection.Attr("src")
  cover = common.StripQuery(cover)
  cover = strings.ReplaceAll(cover, "////", "//")
  if strings.HasPrefix(cover, "//") {
    cover = fmt.Sprintf("https:%v", cover)
  }
  log.Println("cover", cover)

  subSection = section.Find("div.shortinfo").Eq(0)
  if subSection.Nodes == nil {
    return
  }
  var area, author string
  subSection.Find("span").Each(func(i int, s *goquery.Selection) {
    item := strings.TrimSpace(s.Nodes[0].FirstChild.Data)
    if item == "类型：" {
      area = strings.TrimSpace(s.Find("b").Text())
    } else if item == "作者：" {
      author = strings.TrimSpace(s.Find("b").Text())
    }
    return
  })
  log.Println("area", area)
  log.Println("author", author)

  subSection = section.Find("div.desc").Eq(0)
  if subSection.Nodes == nil {
    return
  }
  intro := strings.TrimSpace(subSection.Text())
  log.Println("intro", intro)

  var chapters []*comicsRepositories.ComicChapter
  section = container.Find("div.chaplist").Eq(0)
  if section.Nodes == nil {
    err = errors.New("section chapters not exists")
    return
  }

  chaptersCount := 0

  section.Find("ul.chapterPage > li > a").Each(func(i int, s *goquery.Selection) {
    values := strings.Split(strings.TrimSpace(s.Text()), "-")
    chaptersCount, _ = strconv.Atoi(values[1])
  })
  log.Println("chaptersCount", chaptersCount)

  subSection = section.Find("ul#chapterlist").Eq(0)
  if subSection.Nodes == nil {
    err = errors.New("section chapters items not exists")
    return
  }
  subSection.Find("li > a").Each(func(i int, s *goquery.Selection) {
    chapter := &comicsRepositories.ComicChapter{}
    link, _ := s.Attr("href")
    matches := re.FindStringSubmatch(link)
    if len(matches) == 0 {
      log.Println("id not match", link)
      return
    }
    chapter.ID, _ = strconv.ParseInt(matches[0], 10, 64)
    lastSection = s.Find("h3 > em")
    if lastSection == nil {
      log.Println("chapter title not exists")
      return
    }
    chapter.Title = strings.TrimSpace(lastSection.Text())
    chapter.Photos = []string{}
    chapters = append(chapters, chapter)
  })

  status := 1

  if chaptersCount == 0 {
    chaptersCount = len(chapters)
    status = 12
  }

  if title == "" {
    status = 4
  }

  comic, err := r.ComicsRepository.Get(sourceID)
  if errors.Is(err, gorm.ErrRecordNotFound) {
    r.ComicsRepository.Create(
      sourceID,
      area,
      "",
      title,
      "",
      cover,
      author,
      tags,
      intro,
      chaptersCount,
      &comicsRepositories.ComicData{
        Chapters: chapters,
      },
      time.Now(),
      time.Now(),
      false,
      status,
    )
    r.ComicsRepository.SavePhoto(comic.SourceId, 0, 0, cover)
  } else {
    values := map[string]interface{}{
      "area":     area,
      "title":    title,
      "cover":    cover,
      "author":   author,
      "tags":     datatypes.NewJSONSlice(tags),
      "intro":    intro,
      "chapters": chaptersCount,
      "data": common.JSONMap(&comicsRepositories.ComicData{
        Chapters: chapters,
      }),
    }
    if comic.Status == 0 {
      values["status"] = status
    }
    r.ComicsRepository.Updates(comic, values)
    r.ComicsRepository.SavePhoto(comic.SourceId, 0, 0, cover)
  }

  return
}

func (r *ComicsRepository) Pages(comic *models.Comic) (err error) {
  var comicData *comicsRepositories.ComicData
  buf, _ := comic.Data.MarshalJSON()
  json.Unmarshal(buf, &comicData)

  if comic.Chapters-len(comicData.Chapters) < 28 {
    return
  }

  current := len(comicData.Chapters)/28 + 1

  tr := &http.Transport{
    DisableKeepAlives: true,
    DialContext:       (&net.Dialer{}).DialContext,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(50) * time.Second,
  }

  url := fmt.Sprintf("https://18p.fun/book/chapterlist?pi=%v&bookid=%v", current, comic.SourceId)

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

  var lastSection *goquery.Selection

  re := regexp.MustCompile(`[0-9]+`)

  doc.Find("li > a").Each(func(i int, s *goquery.Selection) {
    chapter := &comicsRepositories.ComicChapter{}
    link, _ := s.Attr("href")
    matches := re.FindStringSubmatch(link)
    if len(matches) == 0 {
      log.Println("id not match", link)
      return
    }
    chapter.ID, _ = strconv.ParseInt(matches[0], 10, 64)
    lastSection = s.Find("h3 > em")
    if lastSection == nil {
      log.Println("chapter title not exists")
      return
    }
    chapter.Title = strings.TrimSpace(lastSection.Text())
    chapter.Photos = []string{}
    comicData.Chapters = append(comicData.Chapters, chapter)
  })

  values := map[string]interface{}{
    "data": common.JSONMap(comicData),
  }
  if comic.Chapters-len(comicData.Chapters) < 28 {
    values["chapters"] = len(comicData.Chapters)
  }

  r.ComicsRepository.Updates(comic, values)

  return
}

func (r *ComicsRepository) Package(comic *models.Comic) (err error) {
  log.Println("comic package", comic.SourceId)

  var file *os.File
  var info os.FileInfo
  var photo *mediaModels.Photo

  crc32q := crc32.MakeTable(0xD5828281)
  timestamp := time.Now().Add(-15 * time.Minute).Unix()

  if comic.Cover != "" {
    hash := sha1.Sum([]byte(comic.Cover))
    urlSha1 := hex.EncodeToString(hash[:])
    photo, err = r.PhotosRepository.Get(comic.Cover, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.ComicsRepository.Update(comic, "status", 2)
      }
      log.Println("package comic cover error", comic.Cover)
      return
    }

    if photo.Node != common.GetEnvInt("SCRAPER_STORAGE_NODE") {
      return
    }

    if photo.IsSynced != true {
      log.Println("waiting for photo syncing", photo.Url, photo.Node)
      mutex := common.NewMutex(
        r.Rdb,
        r.Ctx,
        fmt.Sprintf(config.LOCKS_TASKS_CLOUDS_18P_MEDIA_PHOTOS_SYNC, photo.Filehash),
      )
      if !mutex.Lock(30 * time.Second) {
        return
      }

      c := crc32.Checksum([]byte(photo.Filehash), crc32q)
      src := fmt.Sprintf(
        "%s/photos/%d/%d/%s.%s",
        common.GetEnvString("SCRAPER_STORAGE_PATH"),
        c/233%50,
        c/89%50,
        photo.Filehash,
        photo.Extension,
      )

      dst := path.Join(
        common.GetEnvString("S3FS_STORAGE_PATH"),
        "18p",
        fmt.Sprintf("%v", comic.SourceId),
      )
      log.Println("dst", dst)
      err = os.MkdirAll(dst, os.ModePerm)
      if err != nil {
        mutex.Unlock()
        return
      }

      dst = path.Join(dst, fmt.Sprintf("cover.%s", photo.Extension))
      file, err = os.Open(dst)
      if err == nil {
        info, err = file.Stat()
        if err == nil {
          if info.Size() == photo.Size {
            log.Println("file sync has been finished", src, dst)
            r.PhotosRepository.Update(photo, "is_synced", true)
            os.Remove(src)
            mutex.Unlock()
            return
          }
        }
        os.Remove(dst)
      }

      _, err = os.Open(src)
      if err != nil {
        if errors.Is(err, os.ErrNotExist) {
          log.Println("photo file not exists", src)
          if photo.UpdatedAt.Unix() < timestamp {
            r.PhotosRepository.Delete(photo)
          }
        }
        mutex.Unlock()
        return
      }

      err = common.Copy(src, dst)
      if err == nil {
        log.Println("file sync finished", src, dst)
        r.PhotosRepository.Update(photo, "is_synced", true)
        os.Remove(src)
      }

      mutex.Unlock()
    }
  }

  var comicData *comicsRepositories.ComicData
  buf, _ := comic.Data.MarshalJSON()
  json.Unmarshal(buf, &comicData)

  var chapters []string
  for _, chapter := range comicData.Chapters {
    chapters = append(chapters, chapter.Title)
  }

  for i, chapter := range comicData.Chapters {
    for _, url := range chapter.Photos {
      hash := sha1.Sum([]byte(url))
      urlSha1 := hex.EncodeToString(hash[:])
      photo, err = r.PhotosRepository.Get(url, urlSha1)
      if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
          r.ComicsRepository.Update(comic, "status", 2)
        }
        log.Println("package chapter photo error", chapter.ID, photo.Url)
        return
      }

      if photo.Node != common.GetEnvInt("SCRAPER_STORAGE_NODE") {
        continue
      }

      if photo.IsSynced != true {
        log.Println("waiting for chapter photo syncing", chapter.ID, photo.Url)
        mutex := common.NewMutex(
          r.Rdb,
          r.Ctx,
          fmt.Sprintf(config.LOCKS_TASKS_CLOUDS_18P_MEDIA_PHOTOS_SYNC, photo.Filehash),
        )
        if !mutex.Lock(30 * time.Second) {
          continue
        }

        c := crc32.Checksum([]byte(photo.Filehash), crc32q)
        src := fmt.Sprintf(
          "%s/photos/%d/%d/%s.%s",
          common.GetEnvString("SCRAPER_STORAGE_PATH"),
          c/233%50,
          c/89%50,
          photo.Filehash,
          photo.Extension,
        )

        dst := path.Join(
          common.GetEnvString("S3FS_STORAGE_PATH"),
          "18p",
          fmt.Sprintf("%v", comic.SourceId),
          fmt.Sprintf("%d", i+1),
        )
        log.Println("dst", dst)
        err = os.MkdirAll(dst, os.ModePerm)
        if err != nil {
          mutex.Unlock()
          continue
        }

        var comicPhoto *models.ComicPhoto
        comicPhoto, err = r.ComicsRepository.GetChapterPhoto(comic.SourceId, chapter.ID, photo.Url, photo.UrlSha1)
        if err != nil {
          if errors.Is(err, gorm.ErrRecordNotFound) {
            log.Println("comics chapter photo not exists", comic.SourceId, chapter.ID, photo.Url)
            //h.PhotosRepository.Delete(photo)
            //os.Remove(src)
          }
          mutex.Unlock()
          continue
        }

        dst = path.Join(dst, fmt.Sprintf("%d.%s", comicPhoto.PhotoId, photo.Extension))
        file, err = os.Open(dst)
        if err == nil {
          info, err = file.Stat()
          if err == nil {
            if info.Size() == photo.Size {
              log.Println("file sync has been finished", src, dst)
              r.PhotosRepository.Update(photo, "is_synced", true)
              os.Remove(src)
              mutex.Unlock()
              continue
            }
          }
          os.Remove(dst)
        }

        _, err = os.Open(src)
        if err != nil {
          if errors.Is(err, os.ErrNotExist) {
            log.Println("photo file not exists", src)
            if photo.UpdatedAt.Unix() < timestamp {
              r.PhotosRepository.Delete(photo)
              r.ComicsRepository.Update(comic, "status", 2)
            }
          }
          mutex.Unlock()
          return
        }

        err = common.Copy(src, dst)
        if err == nil {
          log.Println("file sync finished", src, dst)
          r.PhotosRepository.Update(photo, "is_synced", true)
          os.Remove(src)
        }

        mutex.Unlock()
      }
    }
  }

  log.Println("comic packaged status", comic.Status)

  packagepath := fmt.Sprintf(
    "%s/18p/%v",
    common.GetEnvString("SCRAPER_STORAGE_PATH"),
    comic.SourceId,
  )

  err = os.MkdirAll(packagepath, os.ModePerm)
  if err != nil {
    return
  }

  if comic.Status == 2 {
    log.Println("package need to be download")
    r.ComicsRepository.Update(comic, "status", 2)
    return
  }

  dst, err := os.Create(fmt.Sprintf("%s/detail.json", packagepath))
  if err != nil {
    return
  }
  defer dst.Close()

  detail := map[string]interface{}{
    "id":       comic.SourceId,
    "area":     comic.Area,
    "title":    comic.Title,
    "author":   comic.Author,
    "tags":     comic.Tags,
    "intro":    comic.Intro,
    "chapters": chapters,
  }
  content, _ := json.MarshalIndent(detail, "", " ")
  _, err = io.WriteString(dst, string(content))
  if err != nil {
    return
  }

  if comic.Status == 3 {
    r.ComicsRepository.Update(comic, "status", 5)
  }

  return
}

func (r *ComicsRepository) Fix(comic *models.Comic) (err error) {
  log.Println("comic fix", comic.SourceId)

  dst := path.Join(common.GetEnvString("S3FS_STORAGE_PATH"), "18p", fmt.Sprintf("%v", comic.SourceId))
  err = os.MkdirAll(dst, os.ModePerm)
  if err != nil {
    return
  }

  file, err := os.Create(path.Join(dst, "detail.json"))
  if err != nil {
    return
  }
  defer file.Close()

  var comicData *comicsRepositories.ComicData
  buf, _ := comic.Data.MarshalJSON()
  json.Unmarshal(buf, &comicData)

  var chapters []string
  for _, chapter := range comicData.Chapters {
    chapters = append(chapters, chapter.Title)
  }

  detail := map[string]interface{}{
    "id":       comic.SourceId,
    "area":     comic.Area,
    "title":    comic.Title,
    "author":   comic.Author,
    "tags":     comic.Tags,
    "intro":    comic.Intro,
    "chapters": chapters,
  }
  content, _ := json.MarshalIndent(detail, "", " ")
  _, err = io.WriteString(file, string(content))
  if err != nil {
    return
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

  for i, chapter := range comicData.Chapters {
    for j, url := range chapter.Photos {
      hash = sha1.Sum([]byte(url))
      urlSha1 = hex.EncodeToString(hash[:])
      photo, err = r.PhotosRepository.Get(url, urlSha1)
      if errors.Is(err, gorm.ErrRecordNotFound) {
        err = nil
      } else if err != nil {
        return
      } else {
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
        log.Println("chapter", i, j, localpath)
      }
    }
  }

  return
}

func (r *ComicsRepository) Sync(comic *models.Comic) (err error) {
  src := fmt.Sprintf("%v/18p/%v", common.GetEnvString("SCRAPER_STORAGE_PATH"), comic.SourceId)
  dst := fmt.Sprintf("%v/18p/%v", common.GetEnvString("S3FS_STORAGE_PATH"), comic.SourceId)

  timestamp := time.Now().Add(-15 * time.Minute).Unix()

  if _, err = os.Stat(src); err != nil {
    if err != nil {
      if errors.Is(err, os.ErrNotExist) {
        log.Println("comics package is empty", comic.SourceId)
        if comic.UpdatedAt.Unix() < timestamp {
          r.ComicsRepository.Update(comic, "status", 2)
        }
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
    if err == nil {
      err = os.Symlink(dst, src)
    }
  }
  log.Println("src", src, dst, entries)

  return
}
