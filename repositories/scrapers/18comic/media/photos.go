package media

import (
  "bufio"
  "bytes"
  "crypto/sha1"
  "encoding/hex"
  "errors"
  "fmt"
  "hash/crc32"
  "image"
  "image/png"
  "io"
  "log"
  "math/rand"
  "net"
  "net/http"
  "net/url"
  "os"
  "regexp"
  "strconv"
  "time"

  _ "golang.org/x/image/webp"
  _ "image/gif"
  _ "image/jpeg"
  _ "image/png"

  "github.com/h2non/filetype"
  "github.com/rs/xid"
  "github.com/strukturag/libheif/go/heif"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  models "scraper.local/comics/models/18comic/media"
  "scraper.local/comics/repositories"
)

type PhotosRepository struct {
  Db             *gorm.DB
  BlobRepository *repositories.BlobRepository
}

func (r *PhotosRepository) Download(src string, srcSha1 string) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
  }
  session := &net.Dialer{}
  tr.DialContext = session.DialContext

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(50) * time.Second,
  }

  var req *http.Request
  var resp *http.Response

  params := url.Values{}
  params.Add("url", src)
  params.Add("keyword", "JFIF")
  params.Add("binary", "1")

  url := common.GetEnvString("CF_BYPASS_URL")

  req, _ = http.NewRequest("GET", url, nil)
  req.URL.RawQuery = params.Encode()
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

  buf, _ := io.ReadAll(resp.Body)

  hash := sha1.New()
  t := io.TeeReader(bytes.NewBuffer(buf), hash)
  _, err = io.Copy(dst, t)
  if err != nil {
    return
  }

  head := make([]byte, min(261, len(buf)))
  if _, err = dst.ReadAt(head, 0); err != nil {
    if err != io.EOF {
      return
    }
    dst.Read(head)
  }

  kind, _ := filetype.Image(head)
  if kind == filetype.Unknown {
    var c *heif.Context
    c, err = heif.NewContext()
    if err != nil {
      return
    }
    if err = c.ReadFromFile(tmpfile); err != nil {
      return
    }

    var handle *heif.ImageHandle
    handle, err = c.GetPrimaryImageHandle()
    if err != nil {
      return
    }

    var img *heif.Image
    img, err = handle.DecodeImage(heif.ColorspaceUndefined, heif.ChromaUndefined, nil)
    if err != nil {
      return
    }

    var out bytes.Buffer
    var m image.Image

    w := bufio.NewWriter(&out)
    m, err = img.GetImage()
    if err = png.Encode(w, m); err != nil {
      return
    }
    if err = dst.Truncate(0); err != nil {
      return
    }
    if _, err = dst.Seek(0, 0); err != nil {
      return
    }
    if _, err = dst.Write(out.Bytes()); err != nil {
      return
    }
    kind.MIME.Value = "image/png"
    kind.Extension = "png"
  }

  info, err := dst.Stat()
  if err != nil {
    return
  }

  if _, err = dst.Seek(0, 0); err != nil {
    return
  }

  config, _, _ := image.DecodeConfig(dst)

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
  if err := r.Db.Where("url_sha1=? AND url=?", srcSha1, src).Take(&photo).Error; errors.Is(err, gorm.ErrRecordNotFound) {
    photo = &models.Photo{
      ID:        xid.New().String(),
      Url:       src,
      UrlSha1:   srcSha1,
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
    if common.FileExists(localfile) {
      log.Println("file removed", localfile)
      os.Remove(localfile)
    }
    os.Rename(tmpfile, localfile)
    log.Println("image", photo.ID, photo.Url, filehash)
  }

  return
}

func (r *PhotosRepository) Decode(src string, srcSha1 string) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
  }
  session := &net.Dialer{}
  tr.DialContext = session.DialContext

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(50) * time.Second,
  }

  var req *http.Request
  var resp *http.Response

  params := url.Values{}
  params.Add("url", src)
  params.Add("keyword", "JFIF")
  params.Add("binary", "1")

  url := common.GetEnvString("CF_BYPASS_URL")

  req, _ = http.NewRequest("GET", url, nil)
  req.URL.RawQuery = params.Encode()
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

  re := regexp.MustCompile(`\/([0-9]+)\/([^0-9]+|[0-9]+)\.`)

  matches := re.FindStringSubmatch(src)
  if len(matches) == 0 {
    err = errors.New("link is invalid")
    return
  }
  chapterId, _ := strconv.ParseInt(matches[1], 10, 64)
  photoId, _ := strconv.ParseInt(matches[2], 10, 64)

  id := fmt.Sprintf("%d%05d", chapterId, photoId)

  body, err = r.BlobRepository.Adjust(id, body)
  if err != nil {
    return
  }

  hash := sha1.New()
  t := io.TeeReader(bytes.NewBuffer(body), hash)
  _, err = io.Copy(dst, t)
  if err != nil {
    return
  }

  head := make([]byte, min(261, len(body)))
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
  if err := r.Db.Where("url_sha1=? AND url=?", srcSha1, src).Take(&photo).Error; errors.Is(err, gorm.ErrRecordNotFound) {
    photo = &models.Photo{
      ID:        xid.New().String(),
      Url:       src,
      UrlSha1:   srcSha1,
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
    r.Db.Create(&photo)
    if common.FileExists(localfile) {
      log.Println("file removed", localfile)
      os.Remove(localfile)
    }
    os.Rename(tmpfile, localfile)
  }

  return
}

func (r *PhotosRepository) FixDownload(photo *models.Photo) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
  }
  session := &net.Dialer{}
  tr.DialContext = session.DialContext

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(50) * time.Second,
  }

  var req *http.Request
  var resp *http.Response

  params := url.Values{}
  params.Add("url", photo.Url)
  params.Add("keyword", "JFIF")
  params.Add("binary", "1")

  url := common.GetEnvString("CF_BYPASS_URL")

  req, _ = http.NewRequest("GET", url, nil)
  req.URL.RawQuery = params.Encode()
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

  hash := sha1.New()
  t := io.TeeReader(resp.Body, hash)
  _, err = io.Copy(dst, t)
  if err != nil {
    return
  }

  head := make([]byte, 261)
  if _, err = dst.ReadAt(head, 0); err != nil {
    if err != io.EOF {
      return
    }
    dst.Read(head)
  }

  kind, _ := filetype.Image(head)
  if kind == filetype.Unknown {
    var c *heif.Context
    c, err = heif.NewContext()
    if err != nil {
      return
    }
    if err = c.ReadFromFile(tmpfile); err != nil {
      return
    }

    var handle *heif.ImageHandle
    handle, err = c.GetPrimaryImageHandle()
    if err != nil {
      return
    }

    var img *heif.Image
    img, err = handle.DecodeImage(heif.ColorspaceUndefined, heif.ChromaUndefined, nil)
    if err != nil {
      return
    }

    var out bytes.Buffer
    var m image.Image

    w := bufio.NewWriter(&out)
    m, err = img.GetImage()
    if err = png.Encode(w, m); err != nil {
      return
    }
    if err = dst.Truncate(0); err != nil {
      return
    }
    if _, err = dst.Seek(0, 0); err != nil {
      return
    }
    if _, err = dst.Write(out.Bytes()); err != nil {
      return
    }
    kind.MIME.Value = "image/png"
    kind.Extension = "png"
  }

  info, err := dst.Stat()
  if err != nil {
    return
  }

  if _, err = dst.Seek(0, 0); err != nil {
    return
  }

  config, _, _ := image.DecodeConfig(dst)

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

  values := map[string]interface{}{
    "mime":      kind.MIME.Value,
    "width":     config.Width,
    "height":    config.Height,
    "size":      info.Size(),
    "filehash":  filehash,
    "extension": kind.Extension,
    "timestamp": time.Now().UnixMilli(),
    "node":      common.GetEnvInt("SCRAPER_STORAGE_NODE"),
  }
  r.Db.Model(&photo).Updates(values)

  if common.FileExists(localfile) {
    log.Println("file removed", localfile)
    os.Remove(localfile)
  }
  os.Rename(tmpfile, localfile)

  return
}

func (r *PhotosRepository) FixDecode(photo *models.Photo) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
  }
  session := &net.Dialer{}
  tr.DialContext = session.DialContext

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(50) * time.Second,
  }

  var req *http.Request
  var resp *http.Response

  params := url.Values{}
  params.Add("url", photo.Url)
  params.Add("keyword", "JFIF")
  params.Add("binary", "1")

  url := common.GetEnvString("CF_BYPASS_URL")

  req, _ = http.NewRequest("GET", url, nil)
  req.URL.RawQuery = params.Encode()
  resp, err = httpClient.Do(req)
  if err != nil {
    return
  }
  defer resp.Body.Close()

  body, _ := io.ReadAll(resp.Body)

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

  re := regexp.MustCompile(`\/([0-9]+)\/([^0-9]+|[0-9]+)\.`)

  matches := re.FindStringSubmatch(photo.Url)
  if len(matches) == 0 {
    err = errors.New("link is invalid")
    return
  }
  chapterId, _ := strconv.ParseInt(matches[1], 10, 64)
  photoId, _ := strconv.ParseInt(matches[2], 10, 64)

  id := fmt.Sprintf("%d%05d", chapterId, photoId)

  body, err = r.BlobRepository.Adjust(id, body)
  if err != nil {
    return
  }

  hash := sha1.New()
  t := io.TeeReader(bytes.NewBuffer(body), hash)
  _, err = io.Copy(dst, t)
  if err != nil {
    return
  }

  head := make([]byte, min(261, len(body)))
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

  values := map[string]interface{}{
    "mime":      kind.MIME.Value,
    "width":     config.Width,
    "height":    config.Height,
    "size":      info.Size(),
    "filehash":  filehash,
    "extension": kind.Extension,
    "timestamp": time.Now().UnixMilli(),
    "node":      common.GetEnvInt("SCRAPER_STORAGE_NODE"),
  }
  r.Db.Model(&photo).Updates(values)

  if common.FileExists(localfile) {
    log.Println("file removed", localfile)
    os.Remove(localfile)
  }
  os.Rename(tmpfile, localfile)

  return
}
