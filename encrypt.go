package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"

	"golang.org/x/crypto/argon2"
)

func dervinkey(masterpass string, salt []byte) []byte {

	return argon2.IDKey([]byte(masterpass), salt, 1, 64*1024, 4, 32)
}

func encrypt(key []byte, plaintext string) ([]byte, error) {

	// 1 create aes block with driven key
	block, err := aes.NewCipher(key)

	if err != nil {
		return nil, err
	}

	// 2 create gcm block
	gcm, err := cipher.NewGCM(block)

	if err != nil {
		return nil, err
	}

	// 3 create empty slice
	nonce := make([]byte, gcm.NonceSize())

	// 4 fill the slice with random bytes
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// 5 encrypt the plaintext with aes and slic e
	return gcm.Seal(nonce, nonce, []byte(plaintext), nil), nil
}

func decrypt(key []byte, encryptedata []byte) (string, error) {

	// 1 create aes block with driven key
	block, err := aes.NewCipher(key)

	if err != nil {
		return "", err
	}

	// 2 create gcm block
	gcm, err := cipher.NewGCM(block)

	if err != nil {
		return "", err
	}

	// 3 create nonce same size used by gcm
	nonceSize := gcm.NonceSize()

	// verify
	if len(encryptedata) < nonceSize {
		return "", fmt.Errorf("invalid encrypted data")
	}

	// 4 get the nonce part from encryptdata
	nonce := encryptedata[:nonceSize]

	// 5 get the plaintxt
	ciphertext := encryptedata[nonceSize:]

	// 6 decrypt and authenticate :
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)

	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
