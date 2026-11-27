package m4baseline

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/png"

	"github.com/shijianus/EpoCHA/internal/m4baseline/controls"
	"github.com/shijianus/EpoCHA/internal/m4baseline/solver"
)

type ControlResult struct {
	Generator       string `json:"generator"`
	ContractVersion string `json:"contract_version"`
	PublicSHA256    string `json:"public_sha256"`
	Positive        bool   `json:"positive_passed"`
	Corrupt         bool   `json:"corrupt_png_rejected"`
	Version         bool   `json:"wrong_version_rejected"`
	Unsolvable      bool   `json:"unsolvable_rejected"`
}

func runControls(solve func(string, []byte) solver.Outcome) map[string]ControlResult {
	results := map[string]ControlResult{}
	for _, f := range controls.All() {
		digest := sha256.Sum256(f.Public)
		c := ControlResult{Generator: f.Generator, ContractVersion: "v1", PublicSHA256: hex.EncodeToString(digest[:])}
		got := solve(f.Generator, f.Public)
		c.Positive = !got.ParseFailed && !got.GaveUp && got.Answer == f.Answer
		var doc map[string]any
		_ = json.Unmarshal(f.Public, &doc)
		doc["generator_version"] = "unknown"
		raw, _ := json.Marshal(doc)
		got = solve(f.Generator, raw)
		c.Version = got.ParseFailed && got.Answer == ""
		doc["generator_version"] = "v1"
		doc["image_base64"] = "not-a-png"
		raw, _ = json.Marshal(doc)
		got = solve(f.Generator, raw)
		c.Corrupt = got.ParseFailed && got.Answer == ""
		_ = json.Unmarshal(f.Public, &doc)
		if f.Generator == "tile-rotation-v1" {
			doc["initial_masks"] = "000000000"
		} else {
			asset, _ := base64.StdEncoding.DecodeString(doc["image_base64"].(string))
			img, err := png.Decode(bytes.NewReader(asset))
			if err != nil {
				panic(err)
			}
			blank := image.NewGray(img.Bounds())
			for i := range blank.Pix {
				blank.Pix[i] = 255
			}
			var buf bytes.Buffer
			if err := png.Encode(&buf, blank); err != nil {
				panic(err)
			}
			doc["image_base64"] = base64.StdEncoding.EncodeToString(buf.Bytes())
		}
		raw, _ = json.Marshal(doc)
		got = solve(f.Generator, raw)
		c.Unsolvable = (got.ParseFailed || got.GaveUp) && got.Answer == ""
		results[f.Generator] = c
	}
	return results
}

func (c ControlResult) passed() bool { return c.Positive && c.Corrupt && c.Version && c.Unsolvable }
