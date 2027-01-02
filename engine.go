package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

var errRejected = errors.New("challenge-rejected")

const fogVerifierVersion byte = 1
const fogAnswerPurpose = "answer/letters-veil-v2"
const textVerifierVersion byte = 2
const textureTextVerifierVersion byte = 3
const cleanTextVerifierVersion byte = 4
const textAnswerPurpose = "answer/text-recognition-v1"

type engine struct {
	db               *sql.DB
	path             string
	master           []byte
	visualModes      map[string]bool
	generateQuestion func(kind, level, renderMode string) (generated, error)
	telemetry        renderTelemetry
	budgetMu         sync.Mutex
	renderBudgets    map[string]renderPermit
	renderSlots      chan struct{}
}
type powSpec struct {
	Nonce string `json:"nonce"`
	Bits  int    `json:"bits"`
}
type challengeDTO struct {
	TextureBits        []byte     `json:"-"`
	RequiresActivation bool       `json:"requires_activation,omitempty"`
	TextureImages      []string   `json:"texture_images,omitempty"`
	TextureFrames      int        `json:"texture_frames,omitempty"`
	RendererVersion    string     `json:"renderer_version,omitempty"`
	RenderMode         string     `json:"render_mode,omitempty"`
	Presentation       string     `json:"presentation,omitempty"`
	HoldMS             int        `json:"hold_ms,omitempty"`
	Token              string     `json:"challenge"`
	Expires            int64      `json:"expires"`
	Type               string     `json:"type"`
	Mode               string     `json:"mode"`
	Level              string     `json:"level"`
	Instruction        string     `json:"instruction"`
	CaseSensitive      bool       `json:"case_sensitive,omitempty"`
	Image              string     `json:"image,omitempty"`
	Mime               string     `json:"mime,omitempty"`
	Rows               int        `json:"rows"`
	Choices            int        `json:"choices"`
	Text               [][]string `json:"text,omitempty"`
	Pow                powSpec    `json:"pow"`
	Assurance          string     `json:"assurance"`
	Hints              []string   `json:"hints,omitempty"`
}
type redemption struct {
	Token     string `json:"response"`
	Expires   int64  `json:"expires"`
	Assurance string `json:"assurance"`
}
type verification struct {
	Success     bool     `json:"success"`
	ChallengeTS string   `json:"challenge_ts,omitempty"`
	Hostname    string   `json:"hostname,omitempty"`
	Errors      []string `json:"error-codes,omitempty"`
	Assurance   string   `json:"assurance,omitempty"`
	Mode        string   `json:"mode,omitempty"`
}
type claims struct {
	Purpose string `json:"p"`
	ID      string `json:"i"`
	Site    string `json:"s"`
	Origin  string `json:"o"`
	Expires int64  `json:"e"`
	Bits    int    `json:"b,omitempty"`
}

func openEngine(path string, key []byte) (*engine, error) {
	if len(key) != 32 {
		return nil, errors.New("invalid key material")
	}
	u := url.URL{Scheme: "file", Path: path}
	db, err := sql.Open("sqlite", u.String()+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=synchronous(FULL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS sites(id TEXT PRIMARY KEY,digest BLOB NOT NULL,origins TEXT NOT NULL,accessible INTEGER NOT NULL,enabled INTEGER NOT NULL DEFAULT 1);
CREATE TABLE IF NOT EXISTS challenges(id TEXT PRIMARY KEY,site TEXT NOT NULL,origin TEXT NOT NULL,kind TEXT NOT NULL,mode TEXT NOT NULL,level TEXT NOT NULL,expires INTEGER NOT NULL,issued INTEGER NOT NULL,verifier BLOB NOT NULL,nonce TEXT NOT NULL,bits INTEGER NOT NULL,state INTEGER NOT NULL DEFAULT 0);
CREATE INDEX IF NOT EXISTS challenges_exp ON challenges(expires);
CREATE TABLE IF NOT EXISTS responses(id TEXT PRIMARY KEY,site TEXT NOT NULL,origin TEXT NOT NULL,expires INTEGER NOT NULL,issued INTEGER NOT NULL,assurance TEXT NOT NULL,mode TEXT NOT NULL,consumed INTEGER NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS holds(id TEXT PRIMARY KEY REFERENCES challenges(id) ON DELETE CASCADE,progress REAL NOT NULL DEFAULT 0,last_ms INTEGER NOT NULL,down INTEGER NOT NULL DEFAULT 0,speed REAL NOT NULL,phase REAL NOT NULL);
CREATE TABLE IF NOT EXISTS policies(site TEXT PRIMARY KEY,types TEXT NOT NULL,levels TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS visual_policies(site TEXT PRIMARY KEY,modes TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS challenge_renders(challenge_id TEXT PRIMARY KEY REFERENCES challenges(id) ON DELETE CASCADE,render_mode TEXT NOT NULL,renderer_version TEXT NOT NULL,profile TEXT NOT NULL,attempts INTEGER NOT NULL,elapsed_ns INTEGER NOT NULL,image_bytes INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS responses_exp ON responses(expires);`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &engine{db: db, path: path, master: append([]byte(nil), key...), telemetry: renderTelemetry{groups: map[string]renderMetrics{}}, renderBudgets: map[string]renderPermit{}, renderSlots: make(chan struct{}, 2)}, nil
}
func (e *engine) digest(purpose, value string) []byte {
	derive := hmac.New(sha256.New, e.master)
	derive.Write([]byte("epocha-api-v1/" + purpose))
	h := hmac.New(sha256.New, derive.Sum(nil))
	h.Write([]byte(value))
	return h.Sum(nil)
}
func randomID() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		panic("random source unavailable")
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
func (e *engine) sign(c claims) string {
	b, _ := json.Marshal(c)
	s := base64.RawURLEncoding.EncodeToString(b)
	return s + "." + base64.RawURLEncoding.EncodeToString(e.digest(c.Purpose, s))
}
func (e *engine) parse(s, purpose string) (claims, error) {
	var c claims
	if len(s) > 2048 {
		return c, errRejected
	}
	p := strings.Split(s, ".")
	if len(p) != 2 {
		return c, errRejected
	}
	tag, err := base64.RawURLEncoding.DecodeString(p[1])
	if err != nil || subtle.ConstantTimeCompare(tag, e.digest(purpose, p[0])) != 1 {
		return c, errRejected
	}
	b, err := base64.RawURLEncoding.DecodeString(p[0])
	if err != nil || json.Unmarshal(b, &c) != nil || c.Purpose != purpose || c.Expires <= time.Now().Unix() {
		return c, errRejected
	}
	return c, nil
}
func validOrigin(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Host != "" && u.User == nil && u.Path == "" && u.RawQuery == "" && u.Fragment == "" && (u.Scheme == "https" || (u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost")))
}
func (e *engine) putSite(id, secret string, origins []string, accessible bool) error {
	if len(secret) < 8 || len(secret) > 256 {
		return errRejected
	}
	return e.putSiteDigest(id, e.digest("secret", secret), origins, accessible)
}

func (e *engine) putSiteDigest(id string, digest []byte, origins []string, accessible bool) error {
	if len(id) < 1 || len(id) > 80 || len(digest) != 32 || len(origins) == 0 || len(origins) > 20 {
		return errRejected
	}
	for _, o := range origins {
		if !validOrigin(o) {
			return errRejected
		}
	}
	b, _ := json.Marshal(origins)
	_, err := e.db.Exec(`INSERT INTO sites(id,digest,origins,accessible) VALUES(?,?,?,?) ON CONFLICT(id) DO UPDATE SET digest=excluded.digest,origins=excluded.origins,accessible=excluded.accessible,enabled=1`, id, digest, string(b), accessible)
	return err
}
func (e *engine) allowed(ctx context.Context, site, origin string) error {
	var s string
	if err := e.db.QueryRowContext(ctx, "SELECT origins FROM sites WHERE id=? AND enabled=1", site).Scan(&s); err != nil {
		return errRejected
	}
	var origins []string
	if json.Unmarshal([]byte(s), &origins) != nil {
		return errRejected
	}
	found := false
	for _, o := range origins {
		if o == origin {
			found = true
		}
	}
	if !found {
		return errRejected
	}
	return nil
}
func (e *engine) issue(ctx context.Context, site, origin, level, kind, mode string) (challengeDTO, error) {
	return e.issueReplacing(ctx, site, origin, level, kind, mode, "")
}

func (e *engine) issueReplacing(ctx context.Context, site, origin, level, kind, mode, replace string) (challengeDTO, error) {
	return e.issueVisualReplacing(ctx, site, origin, level, kind, mode, replace, "")
}

func (e *engine) issueVisualReplacing(ctx context.Context, site, origin, level, kind, mode, replace, renderMode string, preparation ...bool) (challengeDTO, error) {
	var q challengeDTO
	prepare := len(preparation) > 0 && preparation[0]
	kind = canonicalQuestionType(kind)
	if kind != "entry" && kind != "hold" && kind != textRecognitionType.ID {
		return q, errRejected
	}
	if !validOrigin(origin) || len(site) > 80 {
		return q, errRejected
	}
	if renderMode == "" && kind == textRecognitionType.ID && level == "hell" {
		available := e.textRenderModes(ctx, site)
		if len(available) == 0 {
			return q, errRejected
		}
		renderMode = available[0].ID
	} else if renderMode == "" {
		renderMode = "r027"
	}
	if !validRenderSelection(kind, level, renderMode) {
		return q, errRejected
	}
	if prepare && kind != textRecognitionType.ID {
		return q, errRejected
	}
	prepare = prepare && renderMode == "texture"
	bits, validLevel := challengeWork[level]
	if mode != "visual" || !validLevel || (fogOnlyLevel(level) && kind != textRecognitionType.ID) {
		return q, errRejected
	}
	var previous claims
	if replace != "" {
		var err error
		previous, err = e.parse(replace, "challenge")
		if err != nil || kind != textRecognitionType.ID || mode != "visual" || previous.Site != site || previous.Origin != origin {
			return q, errRejected
		}
	}
	if replace != "" && renderMode == "texture" {
		var issued int64
		if e.db.QueryRowContext(ctx, "SELECT issued FROM challenges WHERE id=? AND site=? AND origin=? AND state=0", previous.ID, site, origin).Scan(&issued) != nil || time.Now().Unix()-issued < 2 {
			return q, errRejected
		}
	}
	if err := e.allowed(ctx, site, origin); err != nil {
		return q, err
	}
	if err := e.visualModeAllowed(ctx, site, renderMode); err != nil {
		return q, err
	}
	var types, levels string
	err := e.db.QueryRowContext(ctx, "SELECT types,levels FROM policies WHERE site=?", site).Scan(&types, &levels)
	if err == nil {
		var ts, ls []string
		if json.Unmarshal([]byte(types), &ts) != nil || json.Unmarshal([]byte(levels), &ls) != nil {
			return q, errRejected
		}
		has := func(xs []string, s string) bool {
			for _, x := range xs {
				if x == s {
					return true
				}
			}
			return false
		}
		if len(ls) > 0 && !has(ls, level) || len(ts) > 0 && !has(ts, kind) {
			return q, errRejected
		}
	} else if err != sql.ErrNoRows {
		return q, err
	}
	render := e.generateQuestion
	if kind == textRecognitionType.ID {
		release, err := e.acquireRender(ctx, site)
		if err != nil {
			return q, err
		}
		defer release()
		var active int
		if err = e.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM challenges WHERE site=? AND state IN (0,2) AND expires>?", site, time.Now().Unix()).Scan(&active); err != nil || active >= 128 {
			return q, errRejected
		}
	}
	started := time.Now()
	var g generated
	if render == nil {
		g, err = generateVisualQuestionContext(ctx, kind, level, renderMode)
	} else {
		g, err = render(kind, level, renderMode)
	}
	elapsed := time.Since(started)
	if err == nil {
		err = ctx.Err()
	}
	if kind == textRecognitionType.ID {
		e.metric(renderMode, level, func(m *renderMetrics) {
			if err == nil {
				m.Generated++
			} else {
				m.Failed++
			}
			m.Attempts += uint64(max(1, g.renderReport.Attempts))
			m.Nanoseconds += uint64(elapsed)
			m.Bytes += uint64(g.imagePayloadBytes())
			for reason, n := range g.renderReport.Reasons {
				m.Reasons[reason] += uint64(n)
			}
		})
	}
	if err != nil {
		return q, err
	}
	id, nonce := randomID(), randomID()
	now := time.Now().Unix()
	expires := now + 300
	if kind == textRecognitionType.ID && renderMode == "texture" {
		expires = now + textureProfiles[level].TTL
	}
	purpose, state := "challenge", 0
	if prepare {
		purpose, state, expires = "texture-load", 2, now+90
	}
	tx, err := e.db.BeginTx(ctx, nil)
	if err != nil {
		return q, err
	}
	defer tx.Rollback()
	if err = e.issuancePolicyTx(ctx, tx, site, origin, kind, level, renderMode); err != nil {
		return q, err
	}
	var replacedMode, replacedLevel string
	if replace != "" {
		if err = tx.QueryRowContext(ctx, "SELECT render_mode,profile FROM challenge_renders WHERE challenge_id=?", previous.ID).Scan(&replacedMode, &replacedLevel); err != nil && err != sql.ErrNoRows {
			return q, err
		}
	}
	expired, err := expiredRenderGroups(ctx, tx, now)
	if err != nil {
		return q, err
	}
	if replace != "" {
		result, err := tx.ExecContext(ctx, `UPDATE challenges SET state=1 WHERE id=? AND site=? AND origin=? AND kind=? AND mode=? AND expires=? AND expires>? AND state=0`,
			previous.ID, site, origin, kind, mode, previous.Expires, time.Now().Unix())
		if err != nil {
			return q, err
		}
		if n, err := result.RowsAffected(); err != nil || n != 1 {
			return q, errRejected
		}
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM challenges WHERE expires<=?", now); err != nil {
		return q, err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM responses WHERE expires<=?", now); err != nil {
		return q, err
	}
	verifier := e.digest("answer", id+":"+g.answer)
	if kind == textRecognitionType.ID {
		version := cleanTextVerifierVersion
		answer := strings.ToUpper(g.answer)
		verifier = append([]byte{version}, e.digest(textAnswerPurpose, id+":"+answer)...)
	}

	r, err := tx.ExecContext(ctx, `INSERT INTO challenges(id,site,origin,kind,mode,level,expires,issued,verifier,nonce,bits,state) SELECT ?,?,?,?,?,?,?,?,?,?,?,? WHERE (SELECT COUNT(*) FROM challenges)<4096 AND (SELECT COUNT(*) FROM challenges WHERE site=? AND state IN (0,2) AND expires>?)<128`, id, site, origin, kind, mode, level, expires, now, verifier, nonce, bits, state, site, now)
	if err != nil {
		return q, err
	}
	n, err := r.RowsAffected()
	if err != nil || n != 1 {
		return q, errRejected
	}
	if kind == textRecognitionType.ID {
		if _, err = tx.ExecContext(ctx, "INSERT INTO challenge_renders VALUES(?,?,?,?,?,?,?)", id, renderMode, visualVersion(renderMode), level, max(1, g.renderReport.Attempts), elapsed.Nanoseconds(), g.imagePayloadBytes()); err != nil {
			return q, err
		}
	}
	var holdMS int
	if kind == "hold" {
		holdMS = map[string]int{"easy": 2850, "standard": 3450, "enhanced": 4000}[level]
		speed := 100000 / float64(holdMS-300)
		if _, err = tx.ExecContext(ctx, "INSERT INTO holds(id,last_ms,speed,phase) VALUES(?,?,?,?)", id, time.Now().UnixMilli(), speed, positionBasedHold); err != nil {
			return q, err
		}
	}
	if err = tx.Commit(); err != nil {
		return q, err
	}
	if kind == textRecognitionType.ID {
		e.metric(renderMode, level, func(m *renderMetrics) { m.Issued++ })
	}
	if replacedMode != "" {
		e.metric(replacedMode, replacedLevel, func(m *renderMetrics) { m.Replaced++ })
	}
	for _, identity := range expired {
		e.metric(identity[0], identity[1], func(m *renderMetrics) { m.Expired++ })
	}
	assurance := "experimental-visual"
	if kind == "entry" || kind == "hold" {
		assurance = "interaction-and-work"
	}
	q = challengeDTO{RequiresActivation: prepare, Token: e.sign(claims{purpose, id, site, origin, expires, bits}), Expires: expires, Type: kind, Mode: mode, Level: level, Instruction: g.instruction, Image: g.image, Mime: g.mime, Rows: g.rows, Choices: 6, Text: g.text, Hints: g.hints, Pow: powSpec{nonce, bits}, Assurance: assurance}
	q.HoldMS = holdMS
	q.CaseSensitive = false
	if kind == textRecognitionType.ID {
		q.Instruction = "从左到右输入六位，不区分大小写。"
		if renderMode == "texture" {
			q.Instruction = textureInstruction
			q.TextureImages, q.TextureFrames = g.textureImages, g.textureFrames
			q.TextureBits = g.textureBits
		}
		if renderMode == "slide" {
			q.Instruction = "滑动找齐六位，不区分大小写。"
		}
		if renderMode == "flashlight" {
			q.Instruction = "从左到右六位，不区分大小写。"
		}
	}
	if kind == textRecognitionType.ID {
		q.RenderMode, q.Presentation, q.RendererVersion = renderMode, visualPresentation(renderMode), visualVersion(renderMode)
	}
	if isLettersType(kind) {
		q.Choices = 0
	}
	return q, nil
}
func validProof(p powSpec, s string) bool {
	if len(s) < 1 || len(s) > 16 {
		return false
	}
	if _, err := strconv.ParseUint(s, 10, 64); err != nil {
		return false
	}
	h := sha256.Sum256([]byte(p.Nonce + ":" + s))
	bits := p.Bits
	for _, v := range h {
		if bits >= 8 {
			if v != 0 {
				return false
			}
			bits -= 8
			continue
		}
		return bits == 0 || v>>(8-bits) == 0
	}
	return true
}
func proof(p powSpec) string {
	for i := uint64(0); ; i++ {
		s := strconv.FormatUint(i, 10)
		if validProof(p, s) {
			return s
		}
	}
}
func (e *engine) redeem(ctx context.Context, token, origin, nonce, answer string) (out redemption, resultErr error) {
	if len(answer) > 64 || len(answer) == 0 {
		return out, errRejected
	}
	c, err := e.parse(token, "challenge")
	if err != nil || c.Origin != origin {
		return out, errRejected
	}
	defer func() { e.recordRedemption(c.ID, resultErr == nil) }()
	tx, err := e.db.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	var verifier []byte
	var p powSpec
	var kind, mode string
	var issued, expires int64
	err = tx.QueryRowContext(ctx, `SELECT c.verifier,c.nonce,c.bits,c.kind,c.mode,c.issued,c.expires FROM challenges c JOIN sites s ON c.site=s.id WHERE c.id=? AND c.site=? AND c.origin=? AND c.expires>? AND c.state=0 AND s.enabled=1`, c.ID, c.Site, c.Origin, time.Now().Unix()).Scan(&verifier, &p.Nonce, &p.Bits, &kind, &mode, &issued, &expires)
	if err != nil || expires != c.Expires || p.Bits != c.Bits || !validProof(p, nonce) {
		return out, errRejected
	}
	if kind == "hold" {
		var progress float64
		if err = tx.QueryRowContext(ctx, "SELECT progress FROM holds WHERE id=?", c.ID).Scan(&progress); err != nil || progress < 100 {
			return out, errRejected
		}
	}
	r, err := tx.ExecContext(ctx, "UPDATE challenges SET state=1 WHERE id=? AND state=0 AND expires>?", c.ID, time.Now().Unix())
	if err != nil {
		return out, err
	}
	n, err := r.RowsAffected()
	if err != nil || n != 1 {
		return out, errRejected
	}
	if !e.matchesAnswer(kind, c.ID, verifier, answer) {
		if err = tx.Commit(); err != nil {
			return out, err
		}
		return out, errRejected
	}
	assurance := "experimental-visual"
	if kind == "entry" || kind == "hold" {
		assurance = "interaction-and-work"
	}
	if mode == "accessible" {
		assurance = "accessible-and-work"
	}
	rid := randomID()
	exp := time.Now().Unix() + 120
	r, err = tx.ExecContext(ctx, `INSERT INTO responses(id,site,origin,expires,issued,assurance,mode) SELECT ?,?,?,?,?,?,? WHERE (SELECT COUNT(*) FROM responses)<4096`, rid, c.Site, c.Origin, exp, issued, assurance, mode)
	if err != nil {
		return out, err
	}
	n, err = r.RowsAffected()
	if err != nil || n != 1 {
		return out, errRejected
	}
	if err = tx.Commit(); err != nil {
		return out, err
	}
	return redemption{Token: e.sign(claims{"response", rid, c.Site, c.Origin, exp, 0}), Expires: exp, Assurance: assurance}, nil
}

func (e *engine) matchesAnswer(kind, id string, verifier []byte, answer string) bool {
	if kind == textRecognitionType.ID {
		if len(verifier) != 1+sha256.Size {
			return false
		}
		switch verifier[0] {
		case textVerifierVersion:
			if !validTextAnswer(answer) {
				return false
			}
		case cleanTextVerifierVersion:
			var ok bool
			answer, ok = normalizeCleanText(answer)
			if !ok {
				return false
			}
		case textureTextVerifierVersion:
			answer = strings.ToUpper(answer)
			if !validTextureResponse(answer) {
				return false
			}
		default:
			return false
		}
		return subtle.ConstantTimeCompare(verifier[1:], e.digest(textAnswerPurpose, id+":"+answer)) == 1
	}
	purpose := "answer"
	if kind == veilLettersType.ID && len(verifier) == 1+sha256.Size && verifier[0] == fogVerifierVersion {
		if !validFogAnswer(answer) {
			return false
		}
		purpose = fogAnswerPurpose
		verifier = verifier[1:]
	} else if isLettersType(kind) {
		// Outstanding unversioned rows still hold the original uppercase digest.
		answer = foldedLetters(answer)
	}
	return subtle.ConstantTimeCompare(verifier, e.digest(purpose, id+":"+answer)) == 1
}
func (e *engine) verify(ctx context.Context, secret, token string) (verification, error) {
	var out verification
	if len(secret) > 256 {
		return out, errRejected
	}
	c, err := e.parse(token, "response")
	if err != nil {
		return out, errRejected
	}
	tx, err := e.db.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	var d []byte
	if err = tx.QueryRowContext(ctx, "SELECT digest FROM sites WHERE id=? AND enabled=1", c.Site).Scan(&d); err != nil || subtle.ConstantTimeCompare(d, e.digest("secret", secret)) != 1 {
		return out, errRejected
	}
	var issued int64
	var assurance, mode string
	err = tx.QueryRowContext(ctx, "SELECT issued,assurance,mode FROM responses WHERE id=? AND site=? AND origin=? AND expires=? AND expires>? AND consumed=0", c.ID, c.Site, c.Origin, c.Expires, time.Now().Unix()).Scan(&issued, &assurance, &mode)
	if err != nil {
		return out, errRejected
	}
	r, err := tx.ExecContext(ctx, "UPDATE responses SET consumed=1 WHERE id=? AND consumed=0 AND expires>?", c.ID, time.Now().Unix())
	if err != nil {
		return out, err
	}
	n, err := r.RowsAffected()
	if err != nil || n != 1 {
		return out, errRejected
	}
	if err = tx.Commit(); err != nil {
		return out, err
	}
	u, _ := url.Parse(c.Origin)
	return verification{Success: true, ChallengeTS: time.Unix(issued, 0).UTC().Format(time.RFC3339), Hostname: u.Hostname(), Assurance: assurance, Mode: mode}, nil
}
func keyFingerprint(key []byte) string { h := sha256.Sum256(key); return hex.EncodeToString(h[:8]) }
func (e *engine) ready(ctx context.Context) error {
	var one int
	if err := e.db.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil {
		return fmt.Errorf("unavailable")
	}
	return nil
}
