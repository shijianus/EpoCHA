package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

const textureBitsetMIME = "application/vnd.epocha.texture-bitset"
const textureFrameBytes = (textureNoiseWidth*textureNoiseHeight + 7) / 8
const textureBitsetMagic = "EPTX01\r\n"

// A single response: 8-byte magic, uint32 LE JSON length, metadata, packed
// final frames (MSB first). No second fetch, cache, media ID or private state.
func sendTextureBits(w http.ResponseWriter, r *http.Request, q challengeDTO) {
	meta, err := json.Marshal(q)
	if err != nil || len(meta) > 8192 || len(q.TextureBits) != textureFrames*textureFrameBytes || q.TextureFrames != textureFrames {
		sendJSON(w, 500, map[string]string{"error": "unavailable"})
		return
	}
	raw := make([]byte, 12+len(meta)+len(q.TextureBits))
	copy(raw, textureBitsetMagic)
	binary.LittleEndian.PutUint32(raw[8:12], uint32(len(meta)))
	copy(raw[12:], meta)
	copy(raw[12+len(meta):], q.TextureBits)
	if len(raw) > 90000 {
		sendJSON(w, 500, map[string]string{"error": "unavailable"})
		return
	}
	w.Header().Set("Vary", "Accept-Encoding")
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		if strings.TrimSpace(part) == "gzip" {
			var out bytes.Buffer
			z, _ := gzip.NewWriterLevel(&out, gzip.BestSpeed)
			_, err = z.Write(raw)
			closeErr := z.Close()
			if err != nil || closeErr != nil || out.Len() > 90000 {
				sendJSON(w, 500, map[string]string{"error": "unavailable"})
				return
			}
			raw = out.Bytes()
			w.Header().Set("Content-Encoding", "gzip")
			break
		}
	}
	w.Header().Set("Content-Type", textureBitsetMIME)
	w.Header().Set("Content-Length", strconv.Itoa(len(raw)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}
