package feature_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"rackhand/tests"
)

func TestTheThemeLaysAFileAndSavedCSSOverTheApp(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "lab.css"), []byte(":root { --primary: #ee1515; }"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "ball.svg"), []byte("<svg/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := tests.New(t, laravelEnv(map[string]string{"RACKHAND_THEME_CSS": filepath.Join(dir, "lab.css"), "RACKHAND_THEME_ASSETS": filepath.Join(dir, "assets")}))
	user := tests.Lab(t, c)

	c.ActingAs(user).From("/settings").PutJSON("/settings/theme", map[string]any{"title": "Professor's Lab", "custom_css": ".dark { --background: #1b1d2a; }"}).AssertRedirect("/settings")
	c.ActingAs(user).From("/settings").PutJSON("/settings/theme", map[string]any{"title": "x", "custom_css": "</style><script>"}).AssertInvalid("custom_css")

	css := c.Get("/theme.css").AssertOK()
	if !strings.HasPrefix(css.Header.Get("Content-Type"), "text/css") || !strings.Contains(css.Body, "#ee1515") || !strings.Contains(css.Body, "#1b1d2a") {
		t.Fatalf("theme.css = %s", css.Body)
	}
	c.Get("/theme/assets/ball.svg").AssertOK()
	c.Get("/theme/assets/../lab.css").AssertNotFound()

	if page := tests.Page(c.ActingAs(user).Get("/settings"), "Settings/Index"); !strings.Contains(page.Body, "Professor's Lab") {
		t.Error("the settings page doesn't show the theme's title")
	}
}
