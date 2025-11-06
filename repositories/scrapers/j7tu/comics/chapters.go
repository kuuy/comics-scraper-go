package comics

import (
  "bytes"
  "crypto/md5"
  "encoding/base64"
  "encoding/json"
  "errors"
  "fmt"
  "github.com/PuerkitoBio/goquery"
  "io"
  "log"
  "net"
  "net/http"
  "strings"
  "time"

  "gorm.io/gorm"

  "scraper.local/comics/common"
  models "scraper.local/comics/models/j7tu"
  repositories "scraper.local/comics/repositories/j7tu"
)

type ChaptersRepository struct {
  Db               *gorm.DB
  ComicsRepository *repositories.ComicsRepository
}

func (r *ChaptersRepository) Process(comic *models.Comic, chapterId int64) (err error) {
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

  location := fmt.Sprintf("%v/v2.5/article/detail", common.GetEnvString("J7TU_API_URL"))

  payload := fmt.Sprintf("id=%v", chapterId)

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

  var detail *ChapterDetailResponse
  json.Unmarshal(body, &detail)

  if detail.Data == nil {
    r.ComicsRepository.Update(comic, "status", 4)
    return
  }

  info := detail.Data
  log.Println("info", info)

  if strings.HasPrefix(info.Cover, "/") {
    info.Cover = fmt.Sprintf("https://jmtp.whtrny.com%v", info.Cover)
  }

  tags := []string{}
  if len(info.Tags) > 0 {
    tags = info.Tags
  }

  doc, err := goquery.NewDocumentFromReader(strings.NewReader(info.Content))
  if err != nil {
    return
  }

  photos := []string{}
  doc.Find("img").Each(func(i int, s *goquery.Selection) {
    photo, _ := s.Attr("src")
    photo = common.StripQuery(photo)
    photo = strings.ReplaceAll(photo, "////", "//")
    if strings.HasPrefix(photo, "/") {
      photo = fmt.Sprintf("https://jmtp.whtrny.com%v", photo)
    }
    photos = append(photos, strings.TrimSpace(photo))
  })

  var comicData *repositories.ComicData
  buf, _ := comic.Data.MarshalJSON()
  json.Unmarshal(buf, &comicData)

  isScrapped := true
  for _, chapter := range comicData.Chapters {
    if chapter.ID == chapterId {
      chapter.Title = info.Title
      chapter.Author = info.Author
      chapter.Tags = tags
      chapter.PhotosCount = len(photos)
      r.ComicsRepository.Updates(comic, map[string]interface{}{
        "data": common.JSONMap(comicData),
      })
      r.ComicsRepository.RemovePhotos(comic.SourceId, chapter.ID)
      for i := 0; i < len(photos); i++ {
        r.ComicsRepository.SavePhoto(comic.SourceId, chapter.ID, i, photos[i])
      }
    } else if chapter.PhotosCount == 0 {
      isScrapped = false
    }
  }

  if comic.Status == 1 && isScrapped {
    r.ComicsRepository.Update(comic, "status", 2)
  }

  return
}
