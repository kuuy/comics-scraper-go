package repositories

import "scraper.local/comics/grpc/services"

type BlobRepository struct {
  Service *services.Blob
}

func (r *BlobRepository) Adjust(id string, src []byte) (des []byte, err error) {
  reply, err := r.Service.Adjust(id, src)
  if err == nil {
    des = reply.Body
  }
  return
}

func (r *BlobRepository) Convert(id string, src []byte) (des []byte, err error) {
  reply, err := r.Service.Convert(id, src)
  if err == nil {
    des = reply.Body
  }
  return
}

func (r *BlobRepository) Fetch(url string) (des []byte, err error) {
  reply, err := r.Service.Fetch(url)
  if err == nil {
    des = reply.Body
  }
  return
}
