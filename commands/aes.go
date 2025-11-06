package commands

import (
  "context"
  "fmt"
  "log"
  "os"

  "github.com/urfave/cli/v2"

  "scraper.local/comics/common"
  "scraper.local/comics/grpc/services"
  "scraper.local/comics/repositories"
)

type AesHandler struct {
  Ctx        context.Context
  Repository *repositories.AesRepository
}

func NewAesCommand() *cli.Command {
  var h AesHandler
  return &cli.Command{
    Name:  "aes",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = AesHandler{
        Ctx: context.Background(),
      }
      h.Repository = &repositories.AesRepository{}
      h.Repository.Service = &services.Aes{
        Ctx: h.Ctx,
      }
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "decrypt-cbc",
        Usage: "",
        Action: func(c *cli.Context) error {
          if err := h.DecryptCBC(); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *AesHandler) DecryptCBC() (err error) {
  log.Println("aes decrypt cbc...")

  //key := []byte{61, 61, 61, 61, 61, 61, 61, 61, 61, 61, 61, 61, 61, 61, 61, 61}
  //iv := []byte{30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 61, 61, 61, 61, 61, 61}

  key := common.GetEnvString("COMICBOX_CBC_KEY")
  iv := common.GetEnvString("COMICBOX_CBC_IV")

  //file, err := os.Open("/home/hadi/comics/storages/photos/47/38/b_0")
  file, err := os.Open("/home/hadi/nodejs/grpc-node/examples/895309.b_1")
  if err != nil {
    return
  }
  defer file.Close()

  info, err := file.Stat()
  if err != nil {
    fmt.Println(err)
    return
  }

  filesize := info.Size()
  ciphertext := make([]byte, filesize)

  _, err = file.Read(ciphertext)
  if err != nil {
    return
  }

  plaintext, err := h.Repository.DecryptCBC(key, iv, ciphertext)
  if err != nil {
    return
  }
  log.Println("plaintext", plaintext)
  return
}
