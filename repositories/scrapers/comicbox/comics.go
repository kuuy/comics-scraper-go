package comicbox

import (
  "bufio"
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
  "net/url"
  "os"
  "os/exec"
  "regexp"
  "strconv"
  "strings"
  "time"

  "github.com/PuerkitoBio/goquery"
  "gorm.io/datatypes"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  models "scraper.local/comics/models/comicbox"
  comicsRepositories "scraper.local/comics/repositories/comicbox"
  mediaRepositories "scraper.local/comics/repositories/comicbox/media"
)

type ComicsRepository struct {
  Db               *gorm.DB
  PhotosRepository *mediaRepositories.PhotosRepository
  ComicsRepository *comicsRepositories.ComicsRepository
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

  params := url.Values{}
  params.Add("o", "mr")
  if current > 1 {
    params.Add("page", fmt.Sprintf("%v", current))
  }

  url := "https://www.comicbox.xyz/booklist"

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

  container = doc.Find("ul.cartoon-hot-ul").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container not exists")
    return
  }

  timestamp := time.Now()

  container.Find("li").Each(func(i int, s *goquery.Selection) {
    section = s.Find("a.cartoon-cover").Eq(0)
    if section.Nodes == nil {
      return
    }
    link, _ := section.Attr("href")
    matches = re.FindStringSubmatch(link)
    if len(matches) == 0 {
      return
    }
    id, _ := strconv.ParseInt(matches[0], 10, 64)

    subSection = section.Find(fmt.Sprintf("div#comic_%v_cover", id)).Eq(0)
    if subSection.Nodes == nil {
      return
    }
    title, _ := subSection.Attr("alt")
    cover, _ := subSection.Attr("data-src")
    cover = common.StripQuery(cover)

    section = s.Find("p.cartoon-item-about").Eq(0)
    if section.Nodes == nil {
      return
    }
    intro := strings.TrimSpace(section.Text())

    section = s.Find("p.cartoon-item-about").Eq(1)
    if section.Nodes == nil {
      return
    }
    matches = re.FindStringSubmatch(section.Text())
    if len(matches) == 0 {
      return
    }
    chapters, _ := strconv.Atoi(matches[0])

    comic, err := r.ComicsRepository.Get(id)
    if errors.Is(err, gorm.ErrRecordNotFound) {
      r.ComicsRepository.Create(
        id,
        title,
        "",
        cover,
        "",
        []string{},
        intro,
        chapters,
        &comicsRepositories.ComicData{
          Chapters: []*comicsRepositories.ComicChapter{},
        },
        timestamp,
        false,
        0,
      )
    } else {
      if comic.Status == 0 {
        r.ComicsRepository.Updates(comic, map[string]interface{}{
          "title":    title,
          "cover":    cover,
          "intro":    intro,
          "chapters": chapters,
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
    Timeout:   time.Duration(15) * time.Second,
  }

  url := fmt.Sprintf("https://www.comicbox.xyz/book/%v", sourceID)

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

  container = doc.Find("div.detail-cover").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container cover not exists")
    return
  }

  section = container.Find(fmt.Sprintf("div#detail_%v_cover", sourceID)).Eq(0)
  if section.Nodes == nil {
    return
  }
  cover, _ := section.Attr("data-src")
  cover = common.StripQuery(cover)
  log.Println("cover", cover)

  container = doc.Find("div.detail-info").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container info not exists")
    return
  }

  section = container.Find("div.detail-tit h1").Eq(0)
  if section.Nodes == nil {
    return
  }
  title := strings.TrimSpace(section.Text())
  log.Println("title", title)

  section = container.Find("p.sub-title").Eq(0)
  if section.Nodes == nil {
    return
  }
  subTitle := strings.TrimSpace(section.Nodes[0].LastChild.Data)
  log.Println("subTitle", subTitle)

  section = container.Find("p.author span.author-name").Eq(0)
  if section.Nodes == nil {
    return
  }
  author := strings.TrimSpace(section.Text())
  log.Println("author", author)

  section = container.Find("div.row-block").Eq(0)
  if section.Nodes == nil {
    return
  }
  subSection = section.Find("p").Eq(0)
  if subSection.Nodes == nil {
    return
  }
  serializing := strings.TrimSpace(subSection.Nodes[0].LastChild.Data)
  var isSerializing bool
  if serializing == "連載中" {
    isSerializing = true
  }
  log.Println("is serializing", isSerializing)
  subSection = section.Find("p").Eq(1)
  if subSection.Nodes == nil {
    return
  }
  subSection = subSection.Find("a").Eq(0)
  if subSection.Nodes == nil {
    return
  }
  area := strings.TrimSpace(subSection.Text())
  log.Println("area", area)
  subSection = section.Find("p").Eq(2)
  if subSection.Nodes == nil {
    return
  }
  updateDate, _ := time.Parse("2006-01-02", strings.TrimSpace(subSection.Nodes[0].LastChild.Data))
  log.Println("update date", updateDate)

  var tags []string
  section = container.Find("div.row-block").Eq(1)
  if section.Nodes == nil {
    return
  }
  section.Find("a").Each(func(i int, s *goquery.Selection) {
    tags = append(tags, strings.TrimSpace(s.Text()))
  })
  log.Println("tag", tags)

  section = container.Find("div.row-block p.detail-docu").Eq(0)
  if section.Nodes == nil {
    return
  }
  intro := section.Text()
  log.Println("intro", intro)

  var chapters []*comicsRepositories.ComicChapter
  container = doc.Find("div.chapter-container").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container chapters not exists")
    return
  }
  container.Find("ol li").Each(func(i int, s *goquery.Selection) {
    section = s.Find("a").Eq(0)
    if section.Nodes == nil {
      return
    }
    link, _ := section.Attr("href")
    matches = re.FindStringSubmatch(link)
    if len(matches) == 0 {
      return
    }
    chapter := &comicsRepositories.ComicChapter{}
    chapter.ID, _ = strconv.ParseInt(matches[0], 10, 64)
    chapter.Title = strings.TrimSpace(s.Text())
    chapter.Photos = []string{}
    chapters = append(chapters, chapter)
  })

  status := 1
  if title == "" {
    status = 4
  }

  comic, err := r.ComicsRepository.Get(sourceID)
  if errors.Is(err, gorm.ErrRecordNotFound) {
    r.ComicsRepository.Create(
      sourceID,
      title,
      subTitle,
      cover,
      author,
      tags,
      intro,
      len(chapters),
      &comicsRepositories.ComicData{
        Chapters: chapters,
      },
      updateDate,
      isSerializing,
      status,
    )
  } else {
    values := map[string]interface{}{
      "area":      area,
      "title":     title,
      "sub_title": subTitle,
      "cover":     cover,
      "author":    author,
      "tags":      datatypes.NewJSONSlice(tags),
      "intro":     intro,
      "chapters":  len(chapters),
      "data": common.JSONMap(&comicsRepositories.ComicData{
        Chapters: chapters,
      }),
      "update_date":    datatypes.Date(updateDate),
      "is_serializing": isSerializing,
    }
    if comic.Status == 0 {
      values["status"] = status
    }
    r.ComicsRepository.Updates(comic, values)
  }

  return
}

func (r *ComicsRepository) Package(comic *models.Comic) (err error) {
  log.Println("comic", comic)

  hash := sha1.Sum([]byte(comic.Cover))
  urlSha1 := hex.EncodeToString(hash[:])
  photo, err := r.PhotosRepository.Get(comic.Cover, urlSha1)
  if err != nil {
    return
  }

  packagepath := fmt.Sprintf(
    "%s/comicbox/%s",
    common.GetEnvString("SCRAPER_STORAGE_PATH"),
    comic.Title,
  )

  err = os.MkdirAll(packagepath, os.ModePerm)
  if err != nil {
    return
  }

  var src, dst *os.File

  dst, err = os.Create(fmt.Sprintf("%s/detail.json", packagepath))
  if err != nil {
    return
  }
  defer dst.Close()

  var comicData *comicsRepositories.ComicData
  buf, _ := comic.Data.MarshalJSON()
  json.Unmarshal(buf, &comicData)

  var chapters []string
  for _, chapter := range comicData.Chapters {
    chapters = append(chapters, chapter.Title)
  }

  detail := map[string]interface{}{
    "id":          comic.SourceId,
    "area":        comic.Area,
    "title":       comic.Title,
    "sub_title":   comic.SubTitle,
    "author":      comic.Author,
    "tags":        comic.Tags,
    "intro":       comic.Intro,
    "update_date": time.Time(comic.UpdateDate).Format("2006-01-02"),
    "chapters":    chapters,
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
    return
  }
  defer src.Close()

  dst, err = os.Create(fmt.Sprintf("%s/cover.%s", packagepath, photo.Extension))
  if err != nil {
    return
  }
  io.Copy(dst, src)
  err = dst.Sync()
  if err != nil {
    return
  }

  for i, chapter := range comicData.Chapters {
    for j, url := range chapter.Photos {
      hash = sha1.Sum([]byte(url))
      urlSha1 = hex.EncodeToString(hash[:])
      photo, err = r.PhotosRepository.Get(url, urlSha1)
      if err != nil {
        log.Println("package chapter photo error", chapter.ID)
        return
      }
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
        return
      }

      chapterpath := fmt.Sprintf("%s/%d", packagepath, i+1)
      err = os.MkdirAll(chapterpath, os.ModePerm)
      if err != nil {
        return
      }
      dst, err = os.Create(fmt.Sprintf("%s/%d.%s", chapterpath, j+1, photo.Extension))
      if err != nil {
        return
      }
      io.Copy(dst, src)
      err = dst.Sync()
      if err != nil {
        return
      }
      log.Println("chapter", i, j, localpath)
    }
  }

  if comic.Status == 3 {
    r.ComicsRepository.Updates(comic, map[string]interface{}{
      "status": 5,
    })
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
  src := fmt.Sprintf("%v/comicbox/%v", common.GetEnvString("SCRAPER_STORAGE_PATH"), comic.Title)
  dst := fmt.Sprintf("%v/comicbox/%v", common.GetEnvString("S3FS_STORAGE_PATH"), comic.SourceId)

  if _, err = os.Stat(src); errors.Is(err, os.ErrNotExist) {
    log.Println("comic package is empty", comic.SourceId)
    return
  }

  log.Println("src", src, dst)

  isFinished := false

  var args []string
  args = append(args, "-avu")
  args = append(args, "--delete")
  args = append(args, fmt.Sprintf("%v/", src))
  args = append(args, dst)
  cmd := exec.Command("/usr/bin/rsync", args...)
  stdout, err := cmd.StdoutPipe()
  cmd.Stderr = cmd.Stdout
  if err != nil {
    return err
  }
  if err = cmd.Start(); err != nil {
    return err
  }
  scanner := bufio.NewScanner(stdout)
  for scanner.Scan() {
    content := scanner.Text()
    if strings.Contains(content, "rsync error") {
      log.Println("rsync error", content)
      err = errors.New(content)
      return
    }
    if strings.Contains(content, "total size is") {
      isFinished = true
    }
  }

  if isFinished {
    err = os.RemoveAll(src)
    if err == nil {
      err = os.Symlink(dst, src)
    }
  } else {
    err = errors.New("sync has not finished")
  }

  return
}
