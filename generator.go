package main

import (
	cryptorand "crypto/rand"
	"fmt"
	"math/rand/v2"
)

func generate(lenght int) []byte {

	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*_-<>~()"
	var (
		i         int
		plaintext []byte
	)

	plaintext = make([]byte, lenght)
	for i = 0; i < lenght; i++ {
		randomIndex := rand.IntN(len(chars))
		plaintext[i] = chars[randomIndex]
	}
	return plaintext
}

func generatesalt(len int) (error, []byte) {

	salt := make([]byte, len)

	// fill the salt with random bytes :
	_, err := cryptorand.Read(salt)
	if err != nil {
		fmt.Println("error : ", err)
		return err, nil
	}
	return err, salt
}
