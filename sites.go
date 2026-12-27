package main

import (
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"
)

// An empty legacy allowlist predates depth letters and must not opt a site in.
func siteAllowsQuestion(types, levels, kind, level string) bool {
	var ts, ls []string
	if json.Unmarshal([]byte(types), &ts) != nil || json.Unmarshal([]byte(levels), &ls) != nil {
		return false
	}
	if len(ls) > 0 && !slices.Contains(ls, level) {
		return false
	}
	return (len(ts) == 0 && kind != depthLettersType.ID) || slices.Contains(ts, kind)
}

func (e *engine) syncSites(sites []siteConfig) error {
	if len(sites) > 32 {
		return errRejected
	}
	sites = append([]siteConfig(nil), sites...)
	for i := range sites {
		var types []string
		seen := map[string]bool{}
		for _, kind := range sites[i].Types {
			kind = canonicalQuestionType(kind)
			if !seen[kind] {
				types = append(types, kind)
				seen[kind] = true
			}
		}
		sites[i].Types = types
	}
	seen := map[string]bool{}
	for _, site := range sites {
		modeSeen := map[string]bool{}
		for _, mode := range site.VisualModes {
			if !e.visualModes[mode] || modeSeen[mode] {
				return errRejected
			}
			modeSeen[mode] = true
		}
		d, err := base64.RawURLEncoding.DecodeString(site.Digest)
		if err != nil || len(d) != 32 || len(site.ID) < 1 || len(site.ID) > 80 || seen[site.ID] || len(site.Origins) == 0 || len(site.Origins) > 20 {
			return errRejected
		}
		seen[site.ID] = true
		for _, o := range site.Origins {
			if !validOrigin(o) {
				return errRejected
			}
		}
		for _, level := range site.Levels {
			if _, valid := challengeWork[level]; !valid {
				return errRejected
			}
		}
		for _, kind := range site.Types {
			found := isLettersType(kind) || kind == depthLettersType.ID
			for _, item := range catalog() {
				if item.ID == kind {
					found = true
				}
			}
			if !found {
				return errRejected
			}
		}
	}
	tx, err := e.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.Query("SELECT id FROM sites WHERE enabled=1")
	if err != nil {
		return err
	}
	var removed []string
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		if !seen[id] {
			removed = append(removed, id)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	invalidate := func(id string) error {
		if _, err := tx.Exec("UPDATE challenges SET state=1 WHERE site=?", id); err != nil {
			return err
		}
		if _, err := tx.Exec("UPDATE responses SET consumed=1 WHERE site=?", id); err != nil {
			return err
		}
		return nil
	}
	for _, id := range removed {
		if err = invalidate(id); err != nil {
			return err
		}
		if _, err = tx.Exec("UPDATE sites SET enabled=0 WHERE id=?", id); err != nil {
			return err
		}
	}
	for _, site := range sites {
		d, _ := base64.RawURLEncoding.DecodeString(site.Digest)
		o, _ := json.Marshal(site.Origins)
		types, _ := json.Marshal(site.Types)
		levels, _ := json.Marshal(site.Levels)
		visualModes, _ := json.Marshal(site.VisualModes)
		oldVisual, visualErr := visualPolicyValue(tx, site.ID)
		if visualErr != nil {
			return visualErr
		}
		var oldD []byte
		var oldO string
		var oldA, enabled int
		err = tx.QueryRow("SELECT digest,origins,accessible,enabled FROM sites WHERE id=?", site.ID).Scan(&oldD, &oldO, &oldA, &enabled)
		if err != nil && err != sql.ErrNoRows {
			return err
		}
		exists := err == nil
		var oldT, oldL string
		policyErr := tx.QueryRow("SELECT types,levels FROM policies WHERE site=?", site.ID).Scan(&oldT, &oldL)
		if policyErr != nil && policyErr != sql.ErrNoRows {
			return policyErr
		}
		wantA := 0
		if site.Accessible {
			wantA = 1
		}
		if exists && (subtle.ConstantTimeCompare(oldD, d) != 1 || oldO != string(o) || oldA != wantA || enabled == 0 || oldT != string(types) || oldL != string(levels) || oldVisual != string(visualModes)) {
			if err = invalidate(site.ID); err != nil {
				return err
			}
		}
		if _, err = tx.Exec(`INSERT INTO sites(id,digest,origins,accessible,enabled) VALUES(?,?,?,?,1) ON CONFLICT(id) DO UPDATE SET digest=excluded.digest,origins=excluded.origins,accessible=excluded.accessible,enabled=1`, site.ID, d, string(o), site.Accessible); err != nil {
			return err
		}
		if _, err = tx.Exec(`INSERT INTO policies(site,types,levels) VALUES(?,?,?) ON CONFLICT(site) DO UPDATE SET types=excluded.types,levels=excluded.levels`, site.ID, string(types), string(levels)); err != nil {
			return err
		}
		if _, err = tx.Exec(`INSERT INTO visual_policies(site,modes) VALUES(?,?) ON CONFLICT(site) DO UPDATE SET modes=excluded.modes`, site.ID, string(visualModes)); err != nil {
			return err
		}
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("site configuration could not commit")
	}
	return nil
}
