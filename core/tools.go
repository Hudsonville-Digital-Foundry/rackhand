package core

import (
	"context"
	"slices"

	"rackhand/actions"
	"rackhand/tools"
)

// Tools are the tools MCP clients see now: the lab's own, the module tools, and the tools of
// every module that's on.
func Tools(ctx context.Context) []tools.Tool {
	all := slices.Concat(tools.Lab(), moduleTools())
	for _, module := range RegistryFrom(ctx).Modules() {
		if Enabled(ctx, module.Manifest().ID) {
			all = append(all, module.Tools()...)
		}
	}

	return all
}

// AllTools are every tool a build can offer, whether its module is on or not.
func AllTools(r *Registry) []tools.Tool {
	all := slices.Concat(tools.Lab(), moduleTools())
	for _, module := range r.Modules() {
		all = append(all, module.Tools()...)
	}

	return all
}

func moduleTools() []tools.Tool {
	return []tools.Tool{
		{
			Name: "modules_list", Title: "List modules",
			Description: "The integrations this Rackhand has, such as Proxmox or UniFi, whether each is on, and its settings (secrets are only reported as saved or not). " +
				"A module's tools are only offered while it's on.",
			Schema: tools.Object(map[string]any{}), Effect: tools.Read,
			Run: func(ctx context.Context, _ tools.Call) (any, error) { return Statuses(ctx) },
		},
		{
			Name: "modules_update", Title: "Turn a module on or off",
			Description: "Turn a module on or off, and change its settings. Turning one on tests the connection first. " +
				"Secrets such as API keys are best entered by the user in the app, so ask them to rather than passing one here.",
			Schema: tools.Object(map[string]any{
				"module":   map[string]any{"type": "string", "description": "The module's id, from modules_list."},
				"enabled":  map[string]any{"type": "boolean"},
				"settings": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}, "description": "Field values by key. Leave out what stays the same."},
			}, "module", "enabled"),
			Effect: tools.Write,
			Run: func(ctx context.Context, call tools.Call) (any, error) {
				in, err := tools.Input[struct {
					Module   string            `json:"module"`
					Enabled  bool              `json:"enabled"`
					Settings map[string]string `json:"settings"`
				}](call)
				if err != nil {
					return nil, err
				}
				module, ok := RegistryFrom(ctx).Find(in.Module)
				if !ok {
					return nil, actions.ErrNotFound
				}
				if err := Configure(ctx, module, in.Enabled, in.Settings); err != nil {
					return nil, err
				}
				return Statuses(ctx)
			},
		},
	}
}
