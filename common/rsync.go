package common

import (
  "io"
  "log"
  "os"
  "path"
)

func Copy(src, dst string) (err error) {
  srcFile, err := os.Open(src)
  if err != nil {
    return
  }
  defer srcFile.Close()

  srcStat, err := srcFile.Stat()
  if err != nil {
    return
  }

  dstFile, err := os.Open(dst)
  if err == nil {
    dstStat, err := dstFile.Stat()
    if err == nil {
      if srcStat.Size() == dstStat.Size() {
        log.Println("file has been synced", src, dst)
        return nil
      }
    }
  }
  dstFile.Close()

  log.Println("file sync now", src, dst)

  dstFile, err = os.Create(dst)
  if err != nil {
    return
  }
  defer dstFile.Close()

  _, err = io.Copy(dstFile, srcFile)
  return
}

func Rsync(src, dst string) (err error) {
  entries, err := os.ReadDir(src)
  if err != nil {
    log.Fatal(err)
  }

  err = os.MkdirAll(dst, os.ModePerm)
  if err != nil {
    return
  }

  for _, f := range entries {
    if f.IsDir() {
      err = Rsync(
        path.Join(src, f.Name()),
        path.Join(dst, f.Name()),
      )
      if err == nil {
        os.Remove(path.Join(src, f.Name()))
      }
      continue
    }

    err = Copy(path.Join(src, f.Name()), path.Join(dst, f.Name()))
    if err == nil {
      log.Println("file sync finished", src, dst)
      os.Remove(path.Join(src, f.Name()))
    }
  }

  return
}
