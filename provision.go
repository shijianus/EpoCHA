package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
)

func provisionSite(e *engine, cfg *configuration, configPath, id, origin, out string, accessible bool) error {
	if len(id) < 1 || len(id) > 80 || !validOrigin(origin) || out == "" || len(cfg.Sites) >= 32 {
		return errRejected
	}
	for _, site := range cfg.Sites {
		if site.ID == id {
			return errRejected
		}
	}
	secret := randomID()
	digest := e.digest("secret", secret)
	site := siteConfig{ID: id, Digest: base64.RawURLEncoding.EncodeToString(digest), Origins: []string{origin}, Accessible: accessible}
	handoff, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	b, _ := json.MarshalIndent(map[string]string{"site_key": id, "secret": secret}, "", "  ")
	if _, err = handoff.Write(b); err != nil {
		handoff.Close()
		return err
	}
	if err = handoff.Sync(); err != nil {
		handoff.Close()
		return err
	}
	if err = handoff.Close(); err != nil {
		return err
	}
	if err = e.putSiteDigest(id, digest, site.Origins, accessible); err != nil {
		return err
	}
	cfg.Sites = append(cfg.Sites, site)
	b, _ = json.MarshalIndent(cfg, "", "  ")
	f, err := os.OpenFile(configPath+".next", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if _, err = f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(configPath+".next", configPath)
}
