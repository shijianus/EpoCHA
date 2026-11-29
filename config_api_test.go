package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestConfigStoresDigestOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := initConfig(path, "https://test.example"); err != nil {
		t.Fatal(err)
	}
	cfg, err := readConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Sites[0].Digest == "" {
		t.Fatal("site digest missing")
	}
	d, err := base64.RawURLEncoding.DecodeString(cfg.Sites[0].Digest)
	if err != nil || len(d) != 32 {
		t.Fatal("invalid digest")
	}
	st, err := os.Stat(path)
	if err != nil || st.Mode().Perm() != 0600 {
		t.Fatal("private permissions")
	}
	if err := initConfig(path, "https://test.example"); err == nil {
		t.Fatal("config overwritten")
	}
}

func TestConfigRemovalAndPolicyChangeInvalidateOutstanding(t *testing.T) {
	e := testEngine(t)
	digest := base64.RawURLEncoding.EncodeToString(e.digest("secret", "test-secret"))
	cfg := configuration{Sites: []siteConfig{{ID: "test", Digest: digest, Origins: []string{"https://test.example"}, Accessible: true}}}
	if err := e.syncSites(cfg.Sites); err != nil {
		t.Fatal(err)
	}
	q := issueTest(t, e)
	r, err := e.redeem(context.Background(), q.Token, "https://test.example", proof(q.Pow), "continue")
	if err != nil {
		t.Fatal(err)
	}
	if err = e.syncSites(nil); err != nil {
		t.Fatal(err)
	}
	if err = e.syncSites(cfg.Sites); err != nil {
		t.Fatal(err)
	}
	if _, err = e.verify(context.Background(), "test-secret", r.Token); err == nil {
		t.Fatal("removal then re-add resurrected token")
	}
	q = issueTest(t, e)
	cfg.Sites[0].Types = []string{"count"}
	if err = e.syncSites(cfg.Sites); err != nil {
		t.Fatal(err)
	}
	if _, err = e.redeem(context.Background(), q.Token, "https://test.example", proof(q.Pow), "continue"); err == nil {
		t.Fatal("old challenge bypassed changed policy")
	}
}

func TestProvisionRetainsCredentialAndStoresOnlyDigest(t *testing.T) {
	e := testEngine(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	out := filepath.Join(dir, "business-credential.json")
	cfg := configuration{Master: base64.RawURLEncoding.EncodeToString(e.master), Base: "https://test.example", DemoSite: "test"}
	if err := provisionSite(e, &cfg, path, "business", "https://business.example", out, true); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var handoff map[string]string
	if json.Unmarshal(b, &handoff) != nil || handoff["secret"] == "" {
		t.Fatal("handoff missing")
	}
	serverConfig, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(serverConfig, []byte(handoff["secret"])) {
		t.Fatal("plaintext secret persisted in server config")
	}
	if err := provisionSite(e, &cfg, path, "other", "https://other.example", out, true); err == nil {
		t.Fatal("credential file overwritten")
	}
	after, err := os.ReadFile(out)
	if err != nil || !bytes.Equal(after, b) {
		t.Fatal("credential file changed")
	}
}
