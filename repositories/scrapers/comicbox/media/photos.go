package media

import (
  "bytes"
  "crypto/sha1"
  "encoding/hex"
  "errors"
  "fmt"
  "hash/crc32"
  "image"
  "io"
  "log"
  "math/rand"
  "net"
  "net/http"
  "os"
  "regexp"
  "strconv"
  "strings"
  "time"

  _ "image/gif"
  _ "image/jpeg"
  _ "image/png"

  "github.com/h2non/filetype"
  "github.com/rs/xid"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  models "scraper.local/comics/models/comicbox/media"
  "scraper.local/comics/repositories"
)

type PhotosRepository struct {
  Db             *gorm.DB
  AesRepository  *repositories.AesRepository
  BlobRepository *repositories.BlobRepository
}

func (r *PhotosRepository) Download(url string, urlSha1 string) (err error) {
  pos := strings.LastIndex(url, ".")

  tr := &http.Transport{
    DisableKeepAlives: true,
  }
  session := &net.Dialer{}
  tr.DialContext = session.DialContext

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(30) * time.Second,
  }

  var req *http.Request
  var resp *http.Response
  var buf []byte

  blob := bytes.NewBuffer(buf)

  key := common.GetEnvString("COMICBOX_CBC_KEY")
  iv := common.GetEnvString("COMICBOX_CBC_IV")

  req, _ = http.NewRequest("GET", fmt.Sprintf("%v.b_0?t=9", url[:pos]), nil)
  resp, err = httpClient.Do(req)
  if err != nil {
    return
  }
  defer resp.Body.Close()

  if resp.StatusCode != http.StatusOK {
    err = errors.New(
      fmt.Sprintf(
        "first request error: status[%s] code[%d]",
        resp.Status,
        resp.StatusCode,
      ),
    )
    return
  }

  body, _ := io.ReadAll(resp.Body)
  buf, err = r.AesRepository.DecryptCBC(key, iv, body)
  if err != nil {
    return
  }

  _, err = io.Copy(blob, bytes.NewBuffer(buf))
  if err != nil {
    return
  }
  log.Println("first copy finished", fmt.Sprintf("%v.b_0?t=9", url[:pos]), body[:50], buf[:50])

  req, _ = http.NewRequest("GET", fmt.Sprintf("%v.b_1?t=9", url[:pos]), nil)
  resp, err = httpClient.Do(req)
  if err != nil {
    return
  }
  defer resp.Body.Close()

  if resp.StatusCode != http.StatusOK {
    err = errors.New(
      fmt.Sprintf(
        "second request error: status[%s] code[%d]",
        resp.Status,
        resp.StatusCode,
      ),
    )
    return
  }

  body, _ = io.ReadAll(resp.Body)
  buf, err = r.AesRepository.DecryptCBC(key, iv, body)
  if err != nil {
    return
  }

  log.Println("second copy finished", fmt.Sprintf("%v.b_1?t=9", url[:pos]), body[:50], buf[:50])

  _, err = io.Copy(blob, bytes.NewBuffer(buf))
  if err != nil {
    return
  }

  tmppath := fmt.Sprintf(
    "%s/.cache/%d/%d",
    common.GetEnvString("SCRAPER_STORAGE_PATH"),
    rand.Intn(50),
    rand.Intn(50),
  )
  err = os.MkdirAll(
    tmppath,
    os.ModePerm,
  )
  if err != nil {
    return
  }

  tmpfile := fmt.Sprintf(
    "%s/%s.download",
    tmppath,
    xid.New().String(),
  )
  dst, err := os.Create(tmpfile)
  if err != nil {
    return
  }
  defer os.Remove(tmpfile)
  defer dst.Close()

  buf = blob.Bytes()

  re := regexp.MustCompile(`\/([0-9]+)\/(?:[0-9]+\/)*([^0-9]+|[0-9]+)\.`)

  matches := re.FindStringSubmatch(url)
  if len(matches) == 0 {
    err = errors.New("link is invalid")
    return
  }
  sourceId, _ := strconv.ParseInt(matches[1], 10, 64)
  chapterId, _ := strconv.ParseInt(matches[2], 10, 64)

  id := fmt.Sprintf("%d%d", sourceId, chapterId)
  log.Println("id", id)

  buf, err = r.BlobRepository.Convert(id, buf)
  if err != nil {
    return
  }

  hash := sha1.New()
  t := io.TeeReader(bytes.NewBuffer(buf), hash)
  _, err = io.Copy(dst, t)
  if err != nil {
    return
  }

  head := make([]byte, 261)
  if _, err = dst.ReadAt(head, 0); err != nil {
    return
  }

  kind, _ := filetype.Image(head)
  if kind == filetype.Unknown {
    err = errors.New("unknow filetype")
    return
  }

  info, err := dst.Stat()
  if err != nil {
    return
  }

  if _, err = dst.Seek(0, 0); err != nil {
    return
  }

  config, _, err := image.DecodeConfig(dst)
  if err != nil {
    return
  }

  filehash := hex.EncodeToString(hash.Sum(nil))
  crc32q := crc32.MakeTable(0xD5828281)
  i := crc32.Checksum([]byte(filehash), crc32q)
  localpath := fmt.Sprintf(
    "%s/photos/%d/%d",
    common.GetEnvString("SCRAPER_STORAGE_PATH"),
    i/233%50,
    i/89%50,
  )
  err = os.MkdirAll(localpath, os.ModePerm)
  if err != nil {
    return
  }
  localfile := fmt.Sprintf(
    "%s/%s.%s",
    localpath,
    filehash,
    kind.Extension,
  )

  var photo *models.Photo
  if err := r.Db.Where("url_sha1=? AND url=?", urlSha1, url).Take(&photo).Error; errors.Is(err, gorm.ErrRecordNotFound) {
    photo = &models.Photo{
      ID:        xid.New().String(),
      Url:       url,
      UrlSha1:   urlSha1,
      Mime:      kind.MIME.Value,
      Width:     config.Width,
      Height:    config.Height,
      Size:      info.Size(),
      Node:      common.GetEnvInt("SCRAPER_STORAGE_NODE"),
      Filehash:  filehash,
      Extension: kind.Extension,
      Timestamp: time.Now().UnixMilli(),
      Status:    1,
    }
    var syncedPhoto *models.Photo
    if err := r.Db.Where("filehash=? AND is_synced=?", filehash, true).Take(&syncedPhoto).Error; err == nil {
      photo.CloudUrl = syncedPhoto.CloudUrl
      photo.IsSynced = true
    }
    r.Db.Create(&photo)
    os.Rename(tmpfile, localfile)
  }

  return
}

func (r *PhotosRepository) Fix(url string, urlSha1 string) (err error) {
  return
}