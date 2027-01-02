package main

import (
	"context"
	"time"
)

// Loading has its own bounded, non-redeemable credential. Activation cannot
// extend an active challenge or bypass the policy checked at issuance.
func (e *engine) activateTexture(ctx context.Context, token, origin string) (challengeDTO, error) {
	var out challengeDTO
	c, err := e.parse(token, "texture-load")
	if err != nil || c.Origin != origin {
		return out, errRejected
	}
	tx, err := e.db.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	var level string
	err = tx.QueryRowContext(ctx, `SELECT c.level FROM challenges c JOIN challenge_renders r ON r.challenge_id=c.id
WHERE c.id=? AND c.site=? AND c.origin=? AND c.kind='text-recognition' AND c.mode='visual'
AND c.state=2 AND c.expires=? AND c.expires>? AND c.bits=? AND r.render_mode='texture'`,
		c.ID, c.Site, c.Origin, c.Expires, time.Now().Unix(), c.Bits).Scan(&level)
	profile, valid := textureProfiles[level]
	if err != nil || !valid {
		return out, errRejected
	}
	if err = e.issuancePolicyTx(ctx, tx, c.Site, c.Origin, textRecognitionType.ID, level, "texture"); err != nil {
		return out, err
	}
	now := time.Now().Unix()
	expires := now + profile.TTL
	r, err := tx.ExecContext(ctx, `UPDATE challenges SET state=0,issued=?,expires=? WHERE id=? AND site=? AND origin=? AND state=2 AND expires=? AND expires>?`,
		now, expires, c.ID, c.Site, c.Origin, c.Expires, now)
	if err != nil {
		return out, err
	}
	if n, err := r.RowsAffected(); err != nil || n != 1 {
		return out, errRejected
	}
	if err = tx.Commit(); err != nil {
		return out, err
	}
	out.Token = e.sign(claims{"challenge", c.ID, c.Site, c.Origin, expires, c.Bits})
	out.Expires = expires
	return out, nil
}
