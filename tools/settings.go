package tools

import (
	"context"

	"rackhand/actions"
)

func settingsTools() []Tool {
	return []Tool{
		{
			Name: "theme_get", Title: "Show the theme",
			Description: "The title Rackhand goes by and the custom CSS laid over its built-in theme.",
			Schema:      object(map[string]any{}), Effect: Read,
			Run: func(ctx context.Context, _ Call) (any, error) { return actions.LoadTheme(ctx) },
		},
		{
			Name: "theme_update", Title: "Change the theme",
			Description: "Change the title, or the custom CSS. The CSS can set any of the color tokens (--background, --card, --primary, " +
				"--success, --warning, --destructive, --info and the rest) and fonts (--theme-font-sans, --theme-font-heading) " +
				"on :root and .dark. Leave out what stays the same.",
			Schema: object(map[string]any{"title": text, "custom_css": text}), Effect: Write,
			Run: func(ctx context.Context, call Call) (any, error) {
				theme, err := actions.LoadTheme(ctx)
				if err != nil {
					return nil, err
				}
				in, err := Input[struct {
					Title     *string `json:"title"`
					CustomCSS *string `json:"custom_css"`
				}](call)
				if err != nil {
					return nil, err
				}
				set(&theme.Title, in.Title)
				set(&theme.CustomCSS, in.CustomCSS)
				return actions.SaveTheme(ctx, theme)
			},
		},
		{
			Name: "audit_list", Title: "List recent changes",
			Description: "The most recent changes made in Rackhand, newest first: who, whether in the app or through a tool, and what.",
			Schema:      object(map[string]any{"limit": with(integer, map[string]any{"minimum": 1, "maximum": 500})}), Effect: Read,
			Run: func(ctx context.Context, call Call) (any, error) {
				in, err := Input[struct {
					Limit int `json:"limit"`
				}](call)
				if err != nil {
					return nil, err
				}
				return actions.AuditLog(ctx, in.Limit)
			},
		},
	}
}
