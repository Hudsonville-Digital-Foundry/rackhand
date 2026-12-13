package actions

import (
	"context"
	"encoding/json/v2"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"rackhand/live"
)

// Theme is how the app looks: the name it goes by, and CSS laid over the built-in theme, which
// can set any of the color and font tokens in resources/css/app.css. A theme file mounted at
// RACKHAND_THEME_CSS comes first; this CSS comes after it.
type Theme struct {
	Title     string `json:"title"`
	CustomCSS string `json:"custom_css"`
}

const DefaultTitle = "Rackhand"

// maxCSS keeps a pasted theme to a sensible size.
const maxCSS = 200_000

func LoadTheme(ctx context.Context) (Theme, error) {
	theme := Theme{Title: DefaultTitle}
	values, err := db.Table("settings").WhereEq("key", "theme").Pluck[string](ctx, "value")
	if err != nil || len(values) == 0 {
		return theme, err
	}
	if err := json.Unmarshal([]byte(values[0]), &theme); err != nil {
		return Theme{Title: DefaultTitle}, nil
	}
	if strings.TrimSpace(theme.Title) == "" {
		theme.Title = DefaultTitle
	}

	return theme, nil
}

func SaveTheme(ctx context.Context, theme Theme) (Theme, error) {
	theme.Title = strings.TrimSpace(theme.Title)
	if theme.Title == "" {
		theme.Title = DefaultTitle
	}
	if len(theme.Title) > 60 {
		return theme, &Problem{"title", "Keep the title to 60 characters."}
	}
	if len(theme.CustomCSS) > maxCSS {
		return theme, &Problem{"custom_css", "The CSS is too long."}
	}
	// The CSS is served as its own stylesheet; refusing markup keeps a paste of a whole HTML
	// snippet from being saved by mistake.
	if strings.Contains(strings.ToLower(theme.CustomCSS), "</") {
		return theme, &Problem{"custom_css", "The CSS can't contain HTML."}
	}

	encoded, err := json.Marshal(theme)
	if err != nil {
		return theme, err
	}
	now := date.Now(ctx)
	_, err = db.Table("settings").Upsert(ctx, []db.Values{{"key": "theme", "value": string(encoded), "created_at": now, "updated_at": now}}, []string{"key"}, []string{"value", "updated_at"})
	if err != nil {
		return theme, err
	}
	Audit(ctx, "theme.updated", theme.Title, nil)
	live.Changed(ctx, "changed the theme")

	return theme, nil
}
