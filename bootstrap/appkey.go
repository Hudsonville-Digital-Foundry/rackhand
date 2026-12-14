package bootstrap

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"os"
	"strings"
)

// SavedAppKey is where docker/entrypoint.sh keeps the key it generates on a container's first start.
const SavedAppKey = "storage/app/.app_key"

// HostedAppKey turns a long random APP_KEY that isn't in the framework's format into a valid
// AES-256 key, so hosting templates can fill APP_KEY with their own secret generators (Render's
// generateValue, Railway's secret(), Coolify's and Dokploy's magic variables), none of which
// produce a "base64:" key of exactly 32 bytes. Keys in the framework's format pass through.
//
// With no APP_KEY at all, it uses the key the container's first start saved in the storage volume,
// so commands run with docker exec or kubectl exec can read encrypted settings too.
func HostedAppKey() {
	key := os.Getenv("APP_KEY")
	if key == "" {
		if saved, err := os.ReadFile(SavedAppKey); err == nil && len(bytes.TrimSpace(saved)) > 0 {
			key = string(bytes.TrimSpace(saved))
			os.Setenv("APP_KEY", key)
		}
	}
	if key == "" || strings.HasPrefix(key, "base64:") || len(key) <= 32 {
		return
	}
	if cipher := os.Getenv("APP_CIPHER"); cipher != "" && !strings.HasPrefix(cipher, "AES-256") {
		return
	}

	sum := sha256.Sum256([]byte(key))
	os.Setenv("APP_KEY", "base64:"+base64.StdEncoding.EncodeToString(sum[:]))
}
