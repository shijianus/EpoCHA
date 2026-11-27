package solver

import (
	"bytes"
	"encoding/json"
	"io"
)

// CheckedSolve is the measurement entry point. An unknown public contract is a
// broken experiment, never a failed attack against an allegedly strong puzzle.
func CheckedSolve(id string, public []byte) (out Outcome) {
	defer func() {
		if recover() != nil {
			out = Outcome{ParseFailed: true, Note: "solver_panic"}
		}
	}()
	if len(public) == 0 || len(public) > 1<<20 {
		return parseFailure("contract_mismatch")
	}
	var header struct {
		Generator string `json:"generator"`
		Version   string `json:"generator_version"`
	}
	dec := json.NewDecoder(bytes.NewReader(public))
	if dec.Decode(&header) != nil || header.Generator != id || header.Version != "v1" {
		return parseFailure("contract_mismatch")
	}
	var extra any
	if dec.Decode(&extra) != io.EOF {
		return parseFailure("contract_mismatch")
	}
	d, err := loadPublic(public)
	if err != nil {
		return parseFailure(err.Error())
	}
	if id != "tile-rotation-v1" {
		ink := false
		for _, v := range d.img.Pix {
			if v < 160 {
				ink = true
				break
			}
		}
		if !ink {
			return giveUp("no visible ink")
		}
	}
	return Solve(id, public)
}
