package davsync

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
)

const iterations = 600000

var envelopeAAD = []byte("MYTide plugin authentication sync v1")

type envelope struct {
	Version int    `json:"version"`
	KDF     string `json:"kdf"`
	Rounds  int    `json:"rounds"`
	Salt    []byte `json:"salt"`
	Nonce   []byte `json:"nonce"`
	Data    []byte `json:"data"`
}

func Seal(d Document, password string) ([]byte, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}
	plain, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	if len(plain) > MaxSize/2 {
		return nil, errors.New("sync data is too large")
	}
	e := envelope{Version: 1, KDF: "PBKDF2-SHA256/AES-256-GCM", Rounds: iterations, Salt: make([]byte, 16), Nonce: make([]byte, 12)}
	rand.Read(e.Salt)
	rand.Read(e.Nonce)
	g, err := makeGCM(password, e.Salt)
	if err != nil {
		return nil, err
	}
	e.Data = g.Seal(nil, e.Nonce, plain, envelopeAAD)
	return json.Marshal(e)
}

func Open(b []byte, password string) (Document, error) {
	var e envelope
	var d Document
	if len(b) > MaxSize {
		return d, errors.New("sync file is too large")
	}
	if err := json.Unmarshal(b, &e); err != nil {
		return d, errors.New("invalid encrypted sync file")
	}
	if e.Version != 1 || e.KDF != "PBKDF2-SHA256/AES-256-GCM" || e.Rounds != iterations || len(e.Salt) != 16 || len(e.Nonce) != 12 {
		return d, errors.New("unsupported encrypted sync format")
	}
	g, err := makeGCM(password, e.Salt)
	if err != nil {
		return d, err
	}
	plain, err := g.Open(nil, e.Nonce, e.Data, envelopeAAD)
	if err != nil {
		return d, errors.New("WebDAV password cannot decrypt this sync file, or the file is damaged")
	}
	if err := json.Unmarshal(plain, &d); err != nil {
		return d, errors.New("invalid sync document")
	}
	return d, d.Validate()
}

func makeGCM(password string, salt []byte) (cipher.AEAD, error) {
	k, err := pbkdf2.Key(sha256.New, password, salt, iterations, 32)
	if err != nil {
		return nil, err
	}
	b, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}
