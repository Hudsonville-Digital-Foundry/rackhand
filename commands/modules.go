package commands

import (
	"context"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"rackhand/actions"
	"rackhand/core"
)

// ListModules shows each module and whether it's on, for checking a lab from the command line.
type ListModules struct{}

func (*ListModules) Name() string        { return "modules:list" }
func (*ListModules) Description() string { return "List the modules and whether each is on" }

func (*ListModules) Run(ctx context.Context, c *console.Console) error {
	statuses, err := core.Statuses(ctx)
	if err != nil {
		return err
	}
	rows := [][]string{}
	for _, s := range statuses {
		state := c.Paint(console.Muted, "off")
		if s.Enabled {
			state = c.Paint(console.Success, "on")
		}
		rows = append(rows, []string{s.ID, s.Name, state})
	}
	c.Table([]string{"ID", "Module", "State"}, rows)

	return nil
}

// ConfigureModule saves a module's settings and turns it on (or off) from the command line, the
// same way the Modules page does: settings are checked against the service before they're saved.
// Secrets can come from standard input as a JSON object, so they never sit in a shell's history or
// a process list.
type ConfigureModule struct {
	off   bool
	stdin bool
}

func (*ConfigureModule) Name() string { return "modules:configure" }
func (*ConfigureModule) Description() string {
	return "Save a module's settings and turn it on, such as modules:configure checks interval=60"
}

func (m *ConfigureModule) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&m.off, "off", false, "Turn the module off instead")
	flags.BoolVar(&m.stdin, "stdin", false, "Also read settings from standard input as a JSON object, such as secrets")
}

func (*ConfigureModule) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "MODULE", Description: "The module's ID, from modules:list", Required: true},
		{Name: "SETTING", Description: "Settings as key=value", Many: true},
	}
}

func (m *ConfigureModule) Run(ctx context.Context, c *console.Console) error {
	module, ok := core.RegistryFrom(ctx).Find(c.Args[0])
	if !ok {
		return fmt.Errorf("there's no module %q; modules:list shows them", c.Args[0])
	}

	values := map[string]string{}
	for _, pair := range c.Args[1:] {
		key, value, found := strings.Cut(pair, "=")
		if !found {
			return fmt.Errorf("%q isn't key=value", pair)
		}
		values[key] = value
	}
	if m.stdin {
		raw, err := io.ReadAll(io.LimitReader(os.Stdin, 1<<20))
		if err != nil {
			return err
		}
		var fromStdin map[string]string
		if err := json.Unmarshal(raw, &fromStdin); err != nil {
			return errors.New("standard input isn't a JSON object of settings, such as {\"api_key\":\"...\"}")
		}
		for key, value := range fromStdin {
			values[key] = value
		}
	}
	known := map[string]bool{}
	for _, field := range module.Fields() {
		known[field.Key] = true
	}
	for key := range values {
		if !known[key] {
			return fmt.Errorf("%s has no setting %q", module.Manifest().Name, key)
		}
	}

	if err := core.Configure(actions.Via(ctx, "console"), module, !m.off, values); err != nil {
		if problem, ok := actions.AsProblem(err); ok {
			return fmt.Errorf("%s: %s", strings.TrimPrefix(problem.Field, "settings."), problem.Message)
		}
		return err
	}
	if m.off {
		c.Successf("%s is off.", module.Manifest().Name)
	} else {
		c.Successf("%s is on.", module.Manifest().Name)
	}

	return nil
}
