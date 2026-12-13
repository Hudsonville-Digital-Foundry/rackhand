// Package core is Rackhand's module system. A module adds an integration, such as Proxmox or
// UniFi: its connection settings, its pages, its background work, and its tools. Each one can be
// turned on and off under Modules, so a lab only runs what it has. bootstrap/modules.go lists the
// modules a build ships with; docs/modules.md explains how to write one.
package core

import (
	"context"

	laravel "go.laravel.com"

	"rackhand/tools"
)

// Module is a Laravel package that also tells Rackhand how to present it. Register (from
// laravel.Package) adds what the module runs: routes, migrations, commands, ticks, and listeners.
// Routes should sit behind RequireEnabled, and background work should check Enabled, so turning a
// module off stops it. Embed Defaults to leave out the optional methods.
type Module interface {
	laravel.Package

	Manifest() Manifest
	// Fields are the module's connection settings, such as an address and an API key.
	Fields() []Field
	// Test checks the settings work, such as by calling the service's API, before they're saved.
	Test(ctx context.Context, settings Settings) error
	// Tools are what Claude and other MCP clients can do with the module. They're offered only
	// while the module is on.
	Tools() []tools.Tool
	// Navigation is the module's entries in the sidebar, shown while it's on.
	Navigation() []NavItem
}

// Defaults gives a module every optional method, returning nothing.
type Defaults struct{}

func (Defaults) Fields() []Field                      { return nil }
func (Defaults) Test(context.Context, Settings) error { return nil }
func (Defaults) Tools() []tools.Tool                  { return nil }
func (Defaults) Navigation() []NavItem                { return nil }

type Manifest struct {
	// ID names the module in URLs, settings, and tool names, such as "proxmox".
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Icon names one of the icons in resources/js/lib/icons.ts.
	Icon string `json:"icon"`
}

// Field is one connection setting. A secret field is stored encrypted and never sent back to the
// browser: leaving it blank on save keeps what's stored.
type Field struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Help        string `json:"help"`
	Placeholder string `json:"placeholder"`
	Secret      bool   `json:"secret"`
	Required    bool   `json:"required"`
	// Kind is "text", "url", "number", "boolean", or "textarea" (such as for a kubeconfig).
	Kind string `json:"kind"`
}

// Settings are a module's saved field values, by key.
type Settings map[string]string

func (s Settings) Bool(key string) bool {
	return s[key] == "true" || s[key] == "1"
}

type NavItem struct {
	Label string `json:"label"`
	Href  string `json:"href"`
	Icon  string `json:"icon"`
}
