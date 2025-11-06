package repositories

import "scraper.local/comics/grpc/services"

type AesRepository struct {
  Service *services.Aes
}

func (r *AesRepository) DecryptCBC(key, iv string, ciphertext []byte) (plaintext []byte, err error) {
  reply, err := r.Service.DecryptCBC(key, iv, ciphertext)
  if err == nil {
    plaintext = reply.Plaintext
  }
  return
}
