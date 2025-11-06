package services

import (
  "context"
  "fmt"
  "math"
  "os"

  "google.golang.org/grpc"
  "google.golang.org/grpc/credentials/insecure"
  "scraper.local/comics/grpc/aes"
)

type Aes struct {
  Ctx       context.Context
  AesClient aes.AesClient
}

func (srv *Aes) Client() aes.AesClient {
  if srv.AesClient == nil {
    conn, err := grpc.Dial(
      fmt.Sprintf("%v:%v", os.Getenv("AES_GRPC_HOST"), os.Getenv("AES_GRPC_PORT")),
      grpc.WithTransportCredentials(insecure.NewCredentials()),
      grpc.WithDefaultCallOptions(
        grpc.MaxCallRecvMsgSize(math.MaxInt64),
        grpc.MaxCallSendMsgSize(math.MaxInt64),
      ),
    )
    if err != nil {
      panic(err.Error())
    }
    srv.AesClient = aes.NewAesClient(conn)
  }
  return srv.AesClient
}

func (srv *Aes) DecryptCBC(key, iv string, ciphertext []byte) (r *aes.DecryptCBCReply, err error) {
  return srv.Client().DecryptCBC(srv.Ctx, &aes.DecryptCBCRequest{Key: key, Iv: iv, Ciphertext: ciphertext})
}
