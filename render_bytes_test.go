package main

import (
	"encoding/base64"
	"testing"
)

func TestR030ExactImageByteAccounting(t *testing.T) {
	for n := 0; n < 80; n++ {
		s := base64.StdEncoding.EncodeToString(make([]byte, n))
		if pngPayloadBytes(s) != n {
			t.Fatalf("PNG byte accounting %d", n)
		}
	}
}
