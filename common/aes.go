package common

import (
  "bytes"
  "crypto/aes"
  "crypto/cipher"
  "errors"
)

func EncryptECB128(plainText, key []byte) ([]byte, error) {
  block, err := aes.NewCipher(key)
  if err != nil {
    return nil, err
  }
  blockSize := block.BlockSize()

  origData := pkcs5Padding(plainText, blockSize)

  var ciphertext []byte
  tmpData := make([]byte, block.BlockSize())
  for index := 0; index < len(origData); index += block.BlockSize() {
    block.Encrypt(tmpData, origData[index:index+block.BlockSize()])
    ciphertext = append(ciphertext, tmpData...)
  }

  return ciphertext, nil
}

func DecryptECB128(cipherText, key []byte) ([]byte, error) {
  block, err := aes.NewCipher(key)
  if err != nil {
    return nil, err
  }
  blockSize := block.BlockSize()
  if len(cipherText)%blockSize != 0 {
    return nil, errors.New("Ciphertext is not padded properly.")
  }

  var origData []byte
  chunk := make([]byte, block.BlockSize())
  for index := 0; index < len(cipherText); index += block.BlockSize() {
    block.Decrypt(chunk, cipherText[index:index+block.BlockSize()])
    origData = append(origData, chunk...)
  }
  origData = pkcs5UnPadding(origData)

  return origData, nil
}

func EncryptAES128(plainText, key, iv []byte) ([]byte, error) {
  block, err := aes.NewCipher(key)
  if err != nil {
    return nil, err
  }
  blockSize := block.BlockSize()
  blockMode := cipher.NewCBCEncrypter(block, iv[:blockSize])

  origData := pkcs5Padding(plainText, blockSize)
  cipherText := make([]byte, len(origData))
  blockMode.CryptBlocks(cipherText, origData)
  return cipherText, nil
}

func DecryptAES128(cipherText, key, iv []byte) ([]byte, error) {
  block, err := aes.NewCipher(key)
  if err != nil {
    return nil, err
  }
  blockSize := block.BlockSize()
  blockMode := cipher.NewCBCDecrypter(block, iv[:blockSize])

  origData := make([]byte, len(cipherText))
  blockMode.CryptBlocks(origData, cipherText)
  origData = pkcs5UnPadding(origData)
  return origData, nil
}

func DecryptAES(cipherText, key, iv []byte) ([]byte, error) {
  block, err := aes.NewCipher(key)
  if err != nil {
    return nil, err
  }
  blockSize := block.BlockSize()
  blockMode := cipher.NewCBCDecrypter(block, iv[:blockSize])

  origData := make([]byte, len(cipherText))
  blockMode.CryptBlocks(origData, cipherText)
  return origData, nil
}

func EncryptCFB(plainText, key, iv []byte) ([]byte, error) {
  block, err := aes.NewCipher(key)
  if err != nil {
    return nil, err
  }
  blockMode := cipher.NewCFBEncrypter(block, iv)

  origData := plainText
  cipherText := make([]byte, len(origData))
  blockMode.XORKeyStream(cipherText, origData)
  return cipherText, nil
}

func DecryptCFB(cipherText, key, iv []byte) ([]byte, error) {
  block, err := aes.NewCipher(key)
  if err != nil {
    return nil, err
  }
  blockMode := cipher.NewCFBDecrypter(block, iv)

  origData := make([]byte, len(cipherText))
  blockMode.XORKeyStream(origData, cipherText)
  return origData, nil
}

func pkcs5Padding(cipherText []byte, blockSize int) []byte {
  padding := blockSize - len(cipherText)%blockSize
  padText := bytes.Repeat([]byte{byte(padding)}, padding)
  return append(cipherText, padText...)
}

func pkcs5UnPadding(origData []byte) []byte {
  length := len(origData)
  unPadding := int(origData[length-1])
  return origData[:(length - unPadding)]
}
