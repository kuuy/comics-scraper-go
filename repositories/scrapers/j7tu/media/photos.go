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
  "math/rand"
  "os"
  "regexp"
  "scraper.local/comics/repositories"
  "time"

  _ "golang.org/x/image/webp"
  _ "image/gif"
  _ "image/jpeg"
  _ "image/png"

  "github.com/h2non/filetype"
  "github.com/rs/xid"
  "gorm.io/gorm"

  "scraper.local/comics/common"
  models "scraper.local/comics/models/j7tu/media"
)

type PhotosRepository struct {
  Db             *gorm.DB
  BlobRepository *repositories.BlobRepository
}

func (r *PhotosRepository) Download(url string, urlSha1 string) (err error) {
  re := regexp.MustCompile(`https://[^/]+\.app/`)

  location := re.ReplaceAllString(url, "https://jmtp.whtrny.com/")
  body, err := r.BlobRepository.Fetch(location)
  if err != nil {
    return
  }

  key := common.GetEnvString("J7TU_CBC_KEY")
  iv := common.GetEnvString("J7TU_CBC_IV")

  buf, err := common.DecryptAES128(body, []byte(key), []byte(iv))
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

  hash := sha1.New()
  t := io.TeeReader(bytes.NewBuffer(buf), hash)
  _, err = io.Copy(dst, t)
  if err != nil {
    return
  }

  head := make([]byte, min(261, len(buf)))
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
    config.Width = 0
    config.Height = 0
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
