package totp

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"time"
)

func GenerateToken(secret string) (string, error) {
	counter := time.Now().Unix() / 30
	decodedBytes, err := base32.StdEncoding.DecodeString(secret)

	if err != nil {
		return "", err
	}

	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, uint64(counter))

	h := hmac.New(sha1.New, decodedBytes)
	h.Write(buf)
	hash := h.Sum(nil)

	offset := hash[len(hash)-1] & 0x0f
	chunk := hash[offset:offset+4]
	
	key := binary.BigEndian.Uint32(chunk) & 0x7fffffff
	token := fmt.Sprintf("%06d", key % 1000000)

	return token, nil
}