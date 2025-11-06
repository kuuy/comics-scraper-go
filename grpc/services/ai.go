package services

import (
  "context"
  "fmt"
  "math"
  "os"

  "google.golang.org/grpc"
  "google.golang.org/grpc/credentials/insecure"
  "scraper.local/comics/grpc/ai"
)

type Ai struct {
  Ctx      context.Context
  AiClient ai.AiClient
}

func (srv *Ai) Client() ai.AiClient {
  if srv.AiClient == nil {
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
    srv.AiClient = ai.NewAiClient(conn)
  }
  return srv.AiClient
}

func (srv *Ai) Translate(from string, to string, contents []string) (r *ai.TranslateReply, err error) {
  return srv.Client().Translate(srv.Ctx, &ai.TranslateRequest{From: from, To: to, Contents: contents})
}
