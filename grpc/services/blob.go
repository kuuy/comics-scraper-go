package services

import (
  "context"
  "fmt"
  "math"
  "os"

  "google.golang.org/grpc"
  "google.golang.org/grpc/credentials/insecure"
  "scraper.local/comics/grpc/blob"
)

type Blob struct {
  Ctx        context.Context
  BlobClient blob.BlobClient
}

func (srv *Blob) Client() blob.BlobClient {
  if srv.BlobClient == nil {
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
    srv.BlobClient = blob.NewBlobClient(conn)
  }
  return srv.BlobClient
}

func (srv *Blob) Adjust(id string, body []byte) (r *blob.AdjustReply, err error) {
  return srv.Client().Adjust(srv.Ctx, &blob.AdjustRequest{Id: id, Body: body})
}

func (srv *Blob) Convert(id string, body []byte) (r *blob.ConvertReply, err error) {
  return srv.Client().Convert(srv.Ctx, &blob.ConvertRequest{Id: id, Body: body})
}

func (srv *Blob) Fetch(url string) (r *blob.FetchReply, err error) {
  return srv.Client().Fetch(srv.Ctx, &blob.FetchRequest{Url: url})
}
