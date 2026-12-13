package commands

import (
	"context"
	"io"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"rackhand/actions"
)

// ImportServices adds the services from a Homepage services.yaml, for moving a lab over from the
// command line (or kubectl exec) without pasting the file into the page.
type ImportServices struct{}

func (*ImportServices) Name() string { return "services:import" }
func (*ImportServices) Description() string {
	return "Add the services from a Homepage services.yaml"
}

func (*ImportServices) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "FILE", Description: "The services.yaml to read, or - for standard input", Required: true}}
}

func (*ImportServices) Run(ctx context.Context, c *console.Console) error {
	var source []byte
	var err error
	if c.Args[0] == "-" {
		source, err = io.ReadAll(os.Stdin)
	} else {
		source, err = os.ReadFile(c.Args[0])
	}
	if err != nil {
		return err
	}

	result, err := actions.ImportHomepage(actions.Via(ctx, "console"), string(source))
	if err != nil {
		return err
	}
	for _, name := range result.Added {
		c.Line("Added " + name)
	}
	c.Successf("Added %d services, skipped %d already on Home.", len(result.Added), len(result.Skipped))

	return nil
}
