package j7tu

import (
  "bytes"
  "context"
  "crypto/md5"
  "crypto/sha1"
  "encoding/base64"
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
  "gorm.io/gorm"

  "scraper.local/comics/common"
  models "scraper.local/comics/models/j7tu"
  mediaModels "scraper.local/comics/models/j7tu/media"
  comicsRepositories "scraper.local/comics/repositories/j7tu"
  mediaRepositories "scraper.local/comics/repositories/j7tu/media"
  mediaScrapersRepositories "scraper.local/comics/repositories/scrapers/j7tu/media"
)

type ComicsRepository struct {
  Db                      *gorm.DB
  Rdb                     *redis.Client
  Ctx                     context.Context
  PhotosRepository        *mediaRepositories.PhotosRepository
  ComicsRepository        *comicsRepositories.ComicsRepository
  PhotosScraperRepository *mediaScrapersRepositories.PhotosRepository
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

  timestamp := time.Now().Unix()

  headers := map[string]string{
    "Content-Type":       "application/x-www-form-urlencoded;charset=utf-8",
    "User-Agent":         "Dalvik/2.1.0 (Linux; U; Android 11; RMX3241 Build/RP1A.200720.011)",
    "sec-ch-ua":          "Not_A Brand\";v=\"8\", \"Chromium\";v=\"120\", \"Google Chrome\";v=\"120\"",
    "sec-ch-ua-mobile":   "?1",
    "sec-ch-ua-platform": "Android",
    "sec-fetch-mode":     "cors",
    "sec-fetch-dest":     "empty",
    "sec-fetch-site":     "cross-site",
    "Ip":                 "0.0.0.0",
    "Token":              common.GetEnvString("J7TU_TOKEN"),
    "Uuid":               common.GetEnvString("J7TU_UUID"),
    "User-Key":           common.GetEnvString("J7TU_OAUTH_ID"),
    "Platform":           "3",
    "Sign":               "",
    "App-Version":        common.GetEnvString("J7TU_VERSION"),
    "Timestamp":          fmt.Sprint(timestamp),
  }

  location := fmt.Sprintf("%v/v2.5/series/manga/list", common.GetEnvString("J7TU_API_URL"))

  payload := fmt.Sprintf(
    "type=1&page=%d&size=20&sort=published_at",
    current,
  )

  key := common.GetEnvString("J7TU_AES_KEY")
  iv := common.GetEnvString("J7TU_AES_IV")

  cipherText, err := common.EncryptAES128([]byte(payload), []byte(key), []byte(iv))
  cipherBase64 := base64.StdEncoding.EncodeToString(cipherText)

  content := fmt.Sprintf(
    "0.0.0.0.3.%v.%v.%v",
    timestamp,
    common.GetEnvString("J7TU_OAUTH_ID"),
    common.GetEnvString("J7TU_UUID"),
  )
  sign := fmt.Sprintf("%x", md5.Sum([]byte(content)))
  content = fmt.Sprintf("%v%v", sign, common.GetEnvString("J7TU_SIGN_KEY"))
  headers["Sign"] = fmt.Sprintf("%x", md5.Sum([]byte(content)))

  req, _ := http.NewRequest("POST", location, bytes.NewBufferString(cipherBase64))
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

  body, _ := io.ReadAll(resp.Body)

  if !strings.Contains(string(body), `"Code"`) {
    cipherText, _ = base64.StdEncoding.DecodeString(string(body))
    body, err = common.DecryptAES128(cipherText, []byte(key), []byte(iv))
    if err != nil {
      return
    }
  }

  var result *ApiResponse
  json.Unmarshal(body, &result)
  if result.Code != 200 {
    err = errors.New(
      fmt.Sprintf(
        "api error: code[%d] %v",
        result.Code,
        result.Message,
      ),
    )
    return
  }

  var listings *ComicListingsResponse
  json.Unmarshal(body, &listings)

  if len(listings.Data) == 0 {
    err = errors.New(
      fmt.Sprintf(
        "empty list: [%v]",
        current,
      ),
    )
    return
  }

  for _, item := range listings.Data {
    if strings.HasPrefix(item.Cover, "/") {
      item.Cover = fmt.Sprintf("https://jmtp.whtrny.com%v", item.Cover)
    }

    addDate, _ := time.Parse("2006-01-02 15:04:05", item.AddDate)
    updateDate, _ := time.Parse("2006-01-02 15:04:05", item.UpdateDate)

    comic, err := r.ComicsRepository.Get(item.ID)
    if errors.Is(err, gorm.ErrRecordNotFound) {
      r.ComicsRepository.Create(
        item.ID,
        "",
        "",
        item.Title,
        "",
        item.Cover,
        item.Author,
        []string{},
        item.Intro,
        0,
        &comicsRepositories.ComicData{
          Chapters: []*comicsRepositories.ComicChapter{},
        },
        addDate,
        updateDate,
        false,
        0,
      )
    } else {
      if comic.Status == 0 {
        r.ComicsRepository.Updates(comic, map[string]interface{}{
          "title": item.Title,
          "cover": item.Cover,
        })
      }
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
    Timeout:   time.Duration(15) * time.Second,
  }

  timestamp := time.Now().Unix()

  headers := map[string]string{
    "Content-Type":       "application/x-www-form-urlencoded;charset=utf-8",
    "User-Agent":         "Dalvik/2.1.0 (Linux; U; Android 11; RMX3241 Build/RP1A.200720.011)",
    "sec-ch-ua":          "Not_A Brand\";v=\"8\", \"Chromium\";v=\"120\", \"Google Chrome\";v=\"120\"",
    "sec-ch-ua-mobile":   "?1",
    "sec-ch-ua-platform": "Android",
    "sec-fetch-mode":     "cors",
    "sec-fetch-dest":     "empty",
    "sec-fetch-site":     "cross-site",
    "Ip":                 "0.0.0.0",
    "Token":              common.GetEnvString("J7TU_TOKEN"),
    "Uuid":               common.GetEnvString("J7TU_UUID"),
    "User-Key":           common.GetEnvString("J7TU_OAUTH_ID"),
    "Platform":           "3",
    "Sign":               "",
    "App-Version":        common.GetEnvString("J7TU_VERSION"),
    "Timestamp":          fmt.Sprint(timestamp),
  }

  location := fmt.Sprintf("%v/v2.5/series/chapters", common.GetEnvString("J7TU_API_URL"))

  payload := fmt.Sprintf("series_id=%v", sourceId)

  key := common.GetEnvString("J7TU_AES_KEY")
  iv := common.GetEnvString("J7TU_AES_IV")

  cipherText, err := common.EncryptAES128([]byte(payload), []byte(key), []byte(iv))
  cipherBase64 := base64.StdEncoding.EncodeToString(cipherText)

  content := fmt.Sprintf(
    "0.0.0.0.3.%v.%v.%v",
    timestamp,
    common.GetEnvString("J7TU_OAUTH_ID"),
    common.GetEnvString("J7TU_UUID"),
  )
  sign := fmt.Sprintf("%x", md5.Sum([]byte(content)))
  content = fmt.Sprintf("%v%v", sign, common.GetEnvString("J7TU_SIGN_KEY"))
  headers["Sign"] = fmt.Sprintf("%x", md5.Sum([]byte(content)))

  req, _ := http.NewRequest("POST", location, bytes.NewBufferString(cipherBase64))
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

  body, _ := io.ReadAll(resp.Body)

  if !strings.Contains(string(body), `"Code"`) {
    cipherText, _ = base64.StdEncoding.DecodeString(string(body))
    body, err = common.DecryptAES128(cipherText, []byte(key), []byte(iv))
    if err != nil {
      return
    }
  }

  var result *ApiResponse
  json.Unmarshal(body, &result)
  if result.Code != 200 {
    err = errors.New(
      fmt.Sprintf(
        "api error: code[%d] %v",
        result.Code,
        result.Message,
      ),
    )
    return
  }

  var listings *ChaptersListingsResponse
  json.Unmarshal(body, &listings)

  var chapters []*comicsRepositories.ComicChapter
  for _, item := range listings.Data.List {
    if strings.HasPrefix(item.Cover, "/") {
      item.Cover = fmt.Sprintf("https://jmtp.whtrny.com%v", item.Cover)
    }

    chapter := &comicsRepositories.ComicChapter{}
    chapter.ID = item.ID
    chapter.Author = item.Author
    chapter.Title = item.Title
    chapter.Tags = []string{}
    chapters = append(chapters, chapter)
    r.ComicsRepository.SavePhoto(sourceId, item.ID, -1, item.Cover)
  }

  comic, err := r.ComicsRepository.Get(sourceId)
  if errors.Is(err, gorm.ErrRecordNotFound) {
    return
  } else {
    r.ComicsRepository.Updates(comic, map[string]interface{}{
      "chapters": len(chapters),
      "data": common.JSONMap(&comicsRepositories.ComicData{
        Chapters: chapters,
      }),
      "status": 1,
    })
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

  url := fmt.Sprintf("https://j7tu.fun/book/chapterlist?pi=%v&bookid=%v", current, comic.SourceId)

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

  var photo *mediaModels.Photo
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

    if photo.IsSynced != true {
      log.Println("waiting for photo syncing", photo.Url, photo.Node)
      return
    }
  }

  var comicData *comicsRepositories.ComicData
  buf, _ := comic.Data.MarshalJSON()
  json.Unmarshal(buf, &comicData)

  target := fmt.Sprintf("%v/j7tu/%v", common.GetEnvString("S3FS_STORAGE_PATH"), comic.SourceId)

  isExists, _ := r.Rdb.SIsMember(r.Ctx, config.REDIS_KEY_SCRAPRES_J7TU_PACKAGE, comic.SourceId).Result()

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
    if comic.Author == "" {
      comic.Author = chapter.Author
    }
    for _, tag := range chapter.Tags {
      if slices.Contains(comic.Tags, tag) {
        comic.Tags = append(comic.Tags, tag)
      }
    }
    chapters = append(chapters, chapter.Title)
  }

  var comicPhotos []*models.ComicPhoto
  comicPhotos, err = r.ComicsRepository.GetPhotos(comic.SourceId)

  for _, comicPhoto := range comicPhotos {
    hash := sha1.Sum([]byte(comicPhoto.Url))
    urlSha1 := hex.EncodeToString(hash[:])
    photo, err = r.PhotosRepository.Get(comicPhoto.Url, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.ComicsRepository.Update(comic, "status", 2)
      }
      log.Println("package chapter photo error", comicPhoto.ChapterId, photo.Url)
      return
    }

    if photo.IsSynced != true {
      log.Println("waiting for photo syncing", photo.Url, photo.Node)
      return
    }
  }

  log.Println("comic packaged status", comic.Status)

  packagepath := fmt.Sprintf(
    "%s/j7tu/%v",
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

func (r *ComicsRepository) RePackage(comic *models.Comic) (err error) {
  log.Println("comic re package", comic.SourceId)

  var photo *mediaModels.Photo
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

    if photo.IsSynced != true {
      log.Println("waiting for photo syncing", photo.Url, photo.Node)
      return
    }
  }

  var comicData *comicsRepositories.ComicData
  buf, _ := comic.Data.MarshalJSON()
  json.Unmarshal(buf, &comicData)

  target := fmt.Sprintf("%v/j7tu/%v", common.GetEnvString("S3FS_STORAGE_PATH"), comic.SourceId)

  isExists, _ := r.Rdb.SIsMember(r.Ctx, config.REDIS_KEY_SCRAPRES_J7TU_PACKAGE, comic.SourceId).Result()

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
    if comic.Author == "" {
      comic.Author = chapter.Author
    }
    for _, tag := range chapter.Tags {
      if !slices.Contains(comic.Tags, tag) {
        comic.Tags = append(comic.Tags, tag)
      }
    }
    chapters = append(chapters, chapter.Title)
  }

  r.Rdb.SAdd(r.Ctx, config.REDIS_KEY_SCRAPRES_J7TU_PACKAGE, comic.SourceId)

  var comicPhotos []*models.ComicPhoto
  comicPhotos, err = r.ComicsRepository.GetPhotos(comic.SourceId)

  for _, comicPhoto := range comicPhotos {
    hash := sha1.Sum([]byte(comicPhoto.Url))
    urlSha1 := hex.EncodeToString(hash[:])
    photo, err = r.PhotosRepository.Get(comicPhoto.Url, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.ComicsRepository.Update(comic, "status", 2)
      }
      log.Println("package chapter photo error", comicPhoto.ChapterId, photo.Url)
      return
    }

    if photo.IsSynced != true {
      log.Println("waiting for photo syncing", photo.Url, photo.Node)
      return
    }
  }

  log.Println("comic packaged status", comic.Status)

  packagepath := fmt.Sprintf(
    "%s/j7tu/%v",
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

  src := fmt.Sprintf("%v/j7tu/%v", common.GetEnvString("SCRAPER_STORAGE_PATH"), comic.SourceId)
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

func (r *ComicsRepository) Check(comic *models.Comic) (err error) {
  dst := fmt.Sprintf("%v/j7tu/%v", common.GetEnvString("S3FS_STORAGE_PATH"), comic.SourceId)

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
  comicPhotos, err = r.ComicsRepository.GetPhotos(comic.SourceId)

  for _, comicPhoto := range comicPhotos {
    dst = path.Join(
      common.GetEnvString("S3FS_STORAGE_PATH"),
      "j7tu",
      fmt.Sprintf("%v", comicPhoto.SourceId),
      fmt.Sprintf("%v", comicPhoto.ChapterId),
    )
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
    var dstPath string
    if comicPhoto.PhotoId == -1 {
      dstPath = path.Join(dst, fmt.Sprintf("cover.%s", photo.Extension))
    } else {
      dstPath = path.Join(dst, fmt.Sprintf("pic_%v.%v", comicPhoto.PhotoId, photo.Extension))
    }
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
  }

  r.ComicsRepository.Update(comic, "status", 100+comic.Status)

  return
}

func (r *ComicsRepository) Fix(comic *models.Comic) (err error) {
  log.Println("comic fix", comic.SourceId)

  dst := path.Join(common.GetEnvString("S3FS_STORAGE_PATH"), "j7tu", fmt.Sprintf("%v", comic.SourceId))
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

  //for i, chapter := range comicData.Chapters {
  //  for j, url := range chapter.Photos {
  //    hash = sha1.Sum([]byte(url))
  //    urlSha1 = hex.EncodeToString(hash[:])
  //    photo, err = r.PhotosRepository.Get(url, urlSha1)
  //    if errors.Is(err, gorm.ErrRecordNotFound) {
  //      err = nil
  //    } else if err != nil {
  //      return
  //    } else {
  //      c := crc32.Checksum([]byte(photo.Filehash), crc32q)
  //      localpath := fmt.Sprintf(
  //        "%s/photos/%d/%d/%s.%s",
  //        common.GetEnvString("SCRAPER_STORAGE_PATH"),
  //        c/233%50,
  //        c/89%50,
  //        photo.Filehash,
  //        photo.Extension,
  //      )
  //      if _, err = os.Stat(localpath); errors.Is(err, os.ErrNotExist) {
  //        err = nil
  //      } else {
  //        os.Remove(localpath)
  //        r.PhotosRepository.Delete(photo)
  //      }
  //      log.Println("chapter", i, j, localpath)
  //    }
  //  }
  //}

  return
}

func (r *ComicsRepository) Sync(comic *models.Comic) (err error) {
  src := fmt.Sprintf("%v/j7tu/%v", common.GetEnvString("SCRAPER_STORAGE_PATH"), comic.SourceId)
  dst := fmt.Sprintf("%v/j7tu/%v", common.GetEnvString("S3FS_STORAGE_PATH"), comic.SourceId)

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
  }
  log.Println("src", src, dst, entries)

  return
}
