package tools

import (
	"context"

	"rackhand/actions"
)

var serviceProperties = map[string]any{
	"name":          text,
	"group":         describe(text, "The heading it sits under on Home, such as Infrastructure or Media."),
	"url":           nullable(text, "Its web address, such as https://grafana.lab.example. Rackhand checks it's up."),
	"icon":          nullable(text, "An icon: a dashboard-icons name such as grafana.png, an mdi- icon such as mdi-server, or an image URL."),
	"description":   nullable(text, "A few words under its name."),
	"device_id":     nullable(integer, "The device that runs it, from devices_list, so the rack view shows what each box runs."),
	"position":      describe(integer, "Where it sorts on Home; lower comes first."),
	"check_enabled": describe(boolean, "Whether Rackhand checks it's up."),
}

type serviceInput struct {
	Name         *string          `json:"name"`
	Group        *string          `json:"group"`
	URL          optional[string] `json:"url"`
	Icon         optional[string] `json:"icon"`
	Description  optional[string] `json:"description"`
	DeviceID     optional[int64]  `json:"device_id"`
	Position     *int             `json:"position"`
	CheckEnabled *bool            `json:"check_enabled"`
}

func (in serviceInput) apply(d actions.ServiceDetails) actions.ServiceDetails {
	set(&d.Name, in.Name)
	set(&d.Group, in.Group)
	set(&d.CheckEnabled, in.CheckEnabled)
	if in.Position != nil {
		d.Position = in.Position
	}
	setOptional(in.URL, &d.URL, same)
	setOptional(in.Icon, &d.Icon, same)
	setOptional(in.Description, &d.Description, same)
	setOptional(in.DeviceID, &d.DeviceID, same)

	return d
}

func serviceTools() []Tool {
	return []Tool{
		{
			Name: "services_list", Title: "List services",
			Description: "What the lab runs, as Home shows it: each service's group, address, the device it runs on, and whether its last check found it up or down.",
			Schema:      object(map[string]any{}), Effect: Read,
			Run: func(ctx context.Context, _ Call) (any, error) { return actions.Services(ctx) },
		},
		{
			Name: "services_create", Title: "Add a service",
			Description: "Add a service to Home.",
			Schema:      object(serviceProperties, "name", "group"), Effect: Write,
			Run: func(ctx context.Context, call Call) (any, error) {
				in, err := Input[serviceInput](call)
				if err != nil {
					return nil, err
				}
				return actions.CreateService(ctx, in.apply(actions.ServiceDetails{CheckEnabled: true}))
			},
		},
		{
			Name: "services_update", Title: "Change a service",
			Description: "Change a service, or place it on the device that runs it. Leave out what stays the same.",
			Schema:      object(with(serviceProperties, map[string]any{"id": id("service")}), "id"), Effect: Write,
			Run: func(ctx context.Context, call Call) (any, error) {
				service, err := byID(call, actions.FindService, ctx)
				if err != nil {
					return nil, err
				}
				in, err := Input[serviceInput](call)
				if err != nil {
					return nil, err
				}
				return actions.UpdateService(ctx, service, in.apply(actions.ServiceDetailsOf(service)))
			},
		},
		{
			Name: "services_import", Title: "Import from Homepage",
			Description: "Add every service in a Homepage services.yaml (groups of services with href, icon, and description). " +
				"Services already on Home under the same group and name are skipped.",
			Schema: object(map[string]any{"yaml": describe(text, "The whole services.yaml.")}, "yaml"), Effect: Write,
			Run: func(ctx context.Context, call Call) (any, error) {
				in, err := Input[struct {
					YAML string `json:"yaml"`
				}](call)
				if err != nil {
					return nil, err
				}
				return actions.ImportHomepage(ctx, in.YAML)
			},
		},
		{
			Name: "services_delete", Title: "Remove a service",
			Description: "Take a service off Home. It changes nothing on the service itself.",
			Schema:      object(map[string]any{"id": id("service")}, "id"), Effect: Write,
			Run: func(ctx context.Context, call Call) (any, error) {
				service, err := byID(call, actions.FindService, ctx)
				if err != nil {
					return nil, err
				}
				return map[string]any{"removed": service.Name}, actions.DeleteService(ctx, service)
			},
		},
	}
}
