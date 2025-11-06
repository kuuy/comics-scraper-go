package hanime1

import (
  "crypto/sha1"
  "encoding/hex"
  "encoding/json"
  "errors"
  "fmt"
  "gorm.io/datatypes"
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
  "gorm.io/gorm"

  "scraper.local/comics/common"
  models "scraper.local/comics/models/hanime1"
  comicsRepositories "scraper.local/comics/repositories/hanime1"
  mediaRepositories "scraper.local/comics/repositories/hanime1/media"
  mediaScrapersRepositories "scraper.local/comics/repositories/scrapers/hanime1/media"
)

type ComicsRepository struct {
  Db                       *gorm.DB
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
    Timeout:   time.Duration(15) * time.Second,
  }

  headers := map[string]string{
    "User-Agent": "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
  }

  url := fmt.Sprintf("https://hanime1.me/comics/search?page=%v", current)

  req, _ := http.NewRequest("GET", url, nil)
  for key, val := range headers {
    req.Header.Set(key, val)
  }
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

  re := regexp.MustCompile(`[0-9]+$`)

  doc, err := goquery.NewDocumentFromReader(resp.Body)
  if err != nil {
    return
  }

  var container *goquery.Selection
  var section *goquery.Selection
  var subSection *goquery.Selection
  var matches []string

  container = doc.Find("div.comics-panel-margin").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container not exists")
    return
  }

  container.Find("div.comic-rows-videos-div").Each(func(i int, s *goquery.Selection) {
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
    log.Println("id", id)

    subSection = section.Find("img").Eq(0)
    if subSection.Nodes == nil {
      return
    }
    cover, _ := subSection.Attr("data-srcset")
    cover = common.StripQuery(cover)
    log.Println("cover", cover)

    section = s.Find("div").Eq(0)
    if section.Nodes == nil {
      return
    }

    subSection = section.Find("div.comic-rows-videos-title").Eq(0)
    if subSection.Nodes == nil {
      return
    }
    title := strings.TrimSpace(subSection.Text())
    log.Println("title", title)

    comic, err := r.ComicsRepository.Get(id)
    if errors.Is(err, gorm.ErrRecordNotFound) {
      r.ComicsRepository.Create(
        id,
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
        time.Now(),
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
  log.Println("comics detail", sourceID)

  tr := &http.Transport{
    DisableKeepAlives: true,
    DialContext:       (&net.Dialer{}).DialContext,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(15) * time.Second,
  }

  headers := map[string]string{
    "User-Agent": "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
  }

  url := fmt.Sprintf("https://hanime1.me/comic/%v", sourceID)

  req, _ := http.NewRequest("GET", url, nil)
  for key, val := range headers {
    req.Header.Set(key, val)
  }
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
  var subSection *goquery.Selection

  container = doc.Find("div.comics-panel-margin").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container body not exists")
    return
  }

  var items []string

  section = container.Find("h3.title").Eq(0)
  if section.Nodes == nil {
    log.Println("title not found")
    return
  }
  items = []string{}
  for _, node := range section.Children().Nodes {
    if node.FirstChild == nil {
      continue
    }
    items = append(items, strings.TrimSpace(node.FirstChild.Data))
  }
  title := strings.Join(items, " ")
  log.Println("title", title)

  section = container.Find("h4.title").Eq(0)
  if section.Nodes == nil {
    log.Println("intro not found")
    return
  }
  items = []string{}
  for _, node := range section.Children().Nodes {
    if node.FirstChild == nil {
      continue
    }
    items = append(items, strings.TrimSpace(node.FirstChild.Data))
  }
  intro := strings.Join(items, " ")
  log.Println("intro", intro)

  var area string
  var tags []string
  var author string

  section = container.Find("div.col-md-4").Eq(0)
  if section.Nodes == nil {
    return
  }
  subSection = container.Find("a > img").Eq(0)
  if subSection.Nodes == nil {
    return
  }
  cover, _ := subSection.Attr("data-src")
  cover = common.StripQuery(cover)
  log.Println("cover", cover)

  section = container.Find("div.comics-metadata-margin-top").Eq(0)
  if section.Nodes == nil {
    return
  }

  section.Find("h5").Each(func(i int, s *goquery.Selection) {
    item := strings.TrimSpace(s.Nodes[0].FirstChild.Data)
    if item == "分類：" {
      area = strings.TrimSpace(s.Find("a").Text())
    } else if item == "標籤：" {
      s.Find("a").Each(func(i int, s *goquery.Selection) {
        tags = append(tags, strings.TrimSpace(s.Text()))
      })
    } else if item == "作者：" {
      author = strings.TrimSpace(s.Find("a").Text())
    }
    return
  })

  log.Println("area", area)
  log.Println("tags", tags)
  log.Println("author", author)

  var chapters []*comicsRepositories.ComicChapter
  chapter := &comicsRepositories.ComicChapter{
    ID:     1,
    Title:  "",
    Photos: []string{},
  }

  container = doc.Find("div.comics-panel-margin").Eq(1)
  if section.Nodes == nil {
    log.Println("chapters container not found")
    return
  }

  container.Find("a > img").Each(func(i int, s *goquery.Selection) {
    photo, _ := s.Attr("data-srcset")
    photo = common.StripQuery(photo)
    chapter.Photos = append(chapter.Photos, photo)
  })

  chapters = append(chapters, chapter)

  log.Println("chapter", chapter)

  comic, err := r.ComicsRepository.Get(sourceID)
  if errors.Is(err, gorm.ErrRecordNotFound) {
    r.ComicsRepository.Create(
      sourceID,
      title,
      "",
      cover,
      author,
      tags,
      intro,
      1,
      &comicsRepositories.ComicData{
        Chapters: chapters,
      },
      time.Now(),
      false,
      2,
    )
  } else {
    values := map[string]interface{}{
      "area":     area,
      "title":    title,
      "cover":    cover,
      "author":   author,
      "tags":     datatypes.NewJSONSlice(tags),
      "intro":    intro,
      "chapters": 1,
      "data": common.JSONMap(&comicsRepositories.ComicData{
        Chapters: chapters,
      }),
    }
    if comic.Status == 0 {
      values["status"] = 2
    }
    r.ComicsRepository.Updates(comic, values)
  }

  return
}

func (r *ComicsRepository) Package(comic *models.Comic) (err error) {
  log.Println("comic package", comic.SourceId)

  hash := sha1.Sum([]byte(comic.Cover))
  urlSha1 := hex.EncodeToString(hash[:])
  photo, err := r.PhotosRepository.Get(comic.Cover, urlSha1)
  if err != nil {
    log.Println("package comic cover error", comic.Cover)
    return
  }

  packagepath := fmt.Sprintf(
    "%s/hanime1/%s",
    common.GetEnvString("SCRAPER_STORAGE_PATH"),
    comic.Title,
  )

  err = os.MkdirAll(packagepath, os.ModePerm)
  if err != nil {
    if errors.Is(err, os.ErrExist) {
      err = nil
    } else if strings.HasSuffix(err.Error(), "file name too long") {
      title := comic.Title
      runes := []rune(title)
      if len(runes) > 64 {
        title = string(runes[:64])
      }
      packagepath = fmt.Sprintf(
        "%s/hanime1/%s",
        common.GetEnvString("SCRAPER_STORAGE_PATH"),
        title,
      )
      err = os.MkdirAll(packagepath, os.ModePerm)
    }
  }
  if err != nil {
    return
  }

  var src, dst *os.File
  var dstStat os.FileInfo

  dst, err = os.Create(fmt.Sprintf("%s/detail.json", packagepath))
  if err != nil {
    return
  }
  defer dst.Close()

  var comicData *comicsRepositories.ComicData
  buf, _ := comic.Data.MarshalJSON()
  json.Unmarshal(buf, &comicData)

  detail := map[string]interface{}{
    "id":        comic.SourceId,
    "area":      comic.Area,
    "title":     comic.Title,
    "sub_title": comic.SubTitle,
    "author":    comic.Author,
    "tags":      comic.Tags,
    "intro":     comic.Intro,
    "add_date":  time.Time(comic.AddDate).Format("2006-01-02"),
    "chapters":  len(comicData.Chapters),
  }
  content, _ := json.MarshalIndent(detail, "", " ")
  _, err = io.WriteString(dst, string(content))
  if err != nil {
    return
  }
  log.Println("package path", packagepath, photo.Url)

  crc32q := crc32.MakeTable(0xD5828281)

  c := crc32.Checksum([]byte(photo.Filehash), crc32q)
  localpath := fmt.Sprintf(
    "%s/photos/%d/%d/%s.%s",
    common.GetEnvString("SCRAPER_STORAGE_PATH"),
    c/233%50,
    c/89%50,
    photo.Filehash,
    photo.Extension,
  )
  src, err = os.Open(fmt.Sprintf(localpath))
  if err != nil {
    if errors.Is(err, os.ErrNotExist) {
      r.PhotosRepository.Delete(photo)
      err = r.PhotosScrapersRepository.Download(comic.Cover, urlSha1)
      if err != nil {
        r.ComicsRepository.Update(comic, "status", 2)
        os.Remove(packagepath)
        return
      }
    }
  }
  defer src.Close()

  if err != nil {
    return
  }

  err = os.Rename(localpath, fmt.Sprintf("%s/cover.%s", packagepath, photo.Extension))
  if err != nil {
    r.ComicsRepository.Update(comic, "status", 2)
    os.Remove(packagepath)
    return
  }
  log.Println("mv photo to package", localpath)

  for i, chapter := range comicData.Chapters {
    for j, url := range chapter.Photos {
      hash = sha1.Sum([]byte(url))
      urlSha1 = hex.EncodeToString(hash[:])
      photo, err = r.PhotosRepository.Get(url, urlSha1)
      if err != nil {
        log.Println("package chapter photo error", chapter.ID)
        continue
      }

      chapterpath := fmt.Sprintf("%s/%d", packagepath, i+1)
      err = os.MkdirAll(chapterpath, os.ModePerm)
      if err != nil {
        if errors.Is(err, os.ErrExist) {
          err = nil
        }
      }
      if err != nil {
        return
      }

      if _, err = os.Stat(fmt.Sprintf("%s/%d.%s", chapterpath, j+1, photo.Extension)); err == nil {
        continue
      }

      dst, err = os.Open(fmt.Sprintf("%s/%d.%s", chapterpath, j+1, photo.Extension))
      if err == nil {
        dstStat, err = dst.Stat()
        if err == nil {
          if dstStat.Size() == photo.Size {
            log.Println("file has been packaged", url)
            continue
          }
        }
      }
      dst.Close()

      c = crc32.Checksum([]byte(photo.Filehash), crc32q)
      localpath = fmt.Sprintf(
        "%s/photos/%d/%d/%s.%s",
        common.GetEnvString("SCRAPER_STORAGE_PATH"),
        c/233%50,
        c/89%50,
        photo.Filehash,
        photo.Extension,
      )
      src, err = os.Open(fmt.Sprintf(localpath))
      if err != nil {
        if errors.Is(err, os.ErrNotExist) {
          r.PhotosRepository.Delete(photo)
          err = r.PhotosScrapersRepository.Download(url, urlSha1)
          if err != nil {
            comic.Status = 2
            r.ComicsRepository.Update(comic, "status", 2)
            os.Remove(packagepath)
            log.Println("photo can not open", url)
            continue
          }
        }
      }

      err = os.Rename(localpath, fmt.Sprintf("%s/%d.%s", chapterpath, j+1, photo.Extension))
      if err != nil {
        comic.Status = 2
        r.ComicsRepository.Update(comic, "status", 2)
        os.Remove(packagepath)
        log.Println("photo can not rename", url)
        continue
      }
      log.Println("chapter", i, j, localpath)
    }
  }

  log.Println("comic packaged status", comic.Status)

  if comic.Status == 3 {
    r.ComicsRepository.Update(comic, "status", 5)
  }

  return
}

func (r *ComicsRepository) Clean(comic *models.Comic) (err error) {
  log.Println("comic", comic)

  var comicData *comicsRepositories.ComicData
  buf, _ := comic.Data.MarshalJSON()
  json.Unmarshal(buf, &comicData)

  crc32q := crc32.MakeTable(0xD5828281)

  hash := sha1.Sum([]byte(comic.Cover))
  urlSha1 := hex.EncodeToString(hash[:])
  photo, err := r.PhotosRepository.Get(comic.Cover, urlSha1)
  if errors.Is(err, gorm.ErrRecordNotFound) {
    err = nil
  }
  if err != nil {
    return
  }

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
  }
  if err == nil {
    os.Remove(localpath)
    r.PhotosRepository.Delete(photo)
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
  src := path.Join(common.GetEnvString("SCRAPER_STORAGE_PATH"), "hanime1", fmt.Sprintf(comic.Title))
  dst := path.Join(common.GetEnvString("S3FS_STORAGE_PATH"), "hanime1", fmt.Sprintf("%v", comic.SourceId))

  if _, err = os.Stat(src); err != nil {
    if strings.HasSuffix(err.Error(), "file name too long") {
      title := comic.Title
      runes := []rune(title)
      if len(runes) > 64 {
        title = string(runes[:64])
      }
      src = path.Join(common.GetEnvString("SCRAPER_STORAGE_PATH"), "hanime1", title)
      _, err = os.Stat(src)
    } else if strings.HasSuffix(err.Error(), "no such file or directory") {
      r.ComicsRepository.Update(comic, "status", 2)
      return
    }
    if errors.Is(err, os.ErrNotExist) {
      log.Println("comic package is empty", comic.SourceId)
    }
    if err != nil {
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
