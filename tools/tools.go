// Package tools describes what Claude and other MCP clients can do in Rackhand. Anything a person
// can do in the app has a tool here or in the module that offers it, and
// tests/feature/tool_coverage_test.go fails when a route that changes something has none.
//
// Tools are named <area>_<verb>, such as devices_create, in snake_case so every MCP client and the
// Claude API accept them. Each runs as the signed-in person. A tool that restarts, reboots, or
// cuts something off says so in its description and asks the model to confirm with the person
// first.
package tools

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"

	"go.laravel.com/auth"

	"rackhand/actions"
	"rackhand/models"
)

// Effect says whether a tool only reads, or changes something.
type Effect string

const (
	Read  Effect = "read"
	Write Effect = "write"
)

type Tool struct {
	Name  string
	Title string
	// Description says what the tool does and when to use it, written for the model that calls it.
	Description string
	// Schema is a JSON Schema for the tool's arguments.
	Schema map[string]any
	Effect Effect
	// Destructive marks a tool that interrupts something running, such as a reboot, so clients
	// can ask before calling it.
	Destructive bool
	Run         func(ctx context.Context, call Call) (any, error)
}

// Call is one call of a tool: who is calling, and with what.
type Call struct {
	User      *models.User
	Arguments jsontext.Value
}

// Lab is the tools for what every Rackhand has: sites, racks, devices, cables, services, the
// theme, and the audit log.
func Lab() []Tool {
	return slices.Concat(siteTools(), rackTools(), deviceTools(), portTools(), cableTools(), serviceTools(), settingsTools())
}

// Run calls tool for user, as a change made through MCP.
func Run(ctx context.Context, user *models.User, tool Tool, arguments jsontext.Value) (any, error) {
	ctx = actions.Via(auth.WithUser(ctx, user), "mcp")

	result, err := tool.Run(ctx, Call{User: user, Arguments: arguments})
	if problem, ok := actions.AsProblem(err); ok {
		return nil, InvalidInput(problem.Field + ": " + problem.Message)
	}
	if errors.Is(err, actions.ErrNotFound) {
		return nil, &Error{Kind: KindNotFound, Message: "Nothing matches that ID."}
	}

	return result, err
}

// Input decodes the call's arguments into T, or returns an error the model can read and correct.
// numeric.Decimal fields accept numbers and strings, and date.Date fields accept 2026-12-31.
func Input[T any](call Call) (T, error) {
	var input T

	arguments := call.Arguments
	if len(arguments) == 0 || string(arguments) == "null" {
		arguments = jsontext.Value("{}")
	}

	if err := json.Unmarshal(arguments, &input); err != nil {
		return input, InvalidInput(err.Error())
	}

	return input, nil
}

// Kind is how a tool failed. Every kind reaches the caller as a tool error rather than a protocol
// error, so a model can adjust and try again.
type Kind string

const (
	KindUnknownTool  Kind = "unknown_tool"
	KindInvalidInput Kind = "invalid_input"
	KindNotFound     Kind = "not_found"
	KindFailed       Kind = "failed"
)

type Error struct {
	Kind    Kind
	Message string
}

func (e *Error) Error() string {
	switch e.Kind {
	case KindUnknownTool:
		return fmt.Sprintf("There is no tool named %s.", e.Message)
	case KindInvalidInput:
		return "The arguments are invalid: " + e.Message
	default:
		return e.Message
	}
}

func InvalidInput(message string) error { return &Error{Kind: KindInvalidInput, Message: message} }

// KindOf returns how err failed, treating any error a tool didn't classify as a failure.
func KindOf(err error) Kind {
	if toolErr, ok := errors.AsType[*Error](err); ok {
		return toolErr.Kind
	}

	return KindFailed
}

func object(properties map[string]any, required ...string) map[string]any {
	schema := map[string]any{"type": "object", "properties": properties}
	if len(required) > 0 {
		schema["required"] = required
	}

	return schema
}

func with(properties map[string]any, more map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range properties {
		out[k] = v
	}
	for k, v := range more {
		out[k] = v
	}

	return out
}

var (
	integer = map[string]any{"type": "integer"}
	text    = map[string]any{"type": "string"}
	boolean = map[string]any{"type": "boolean"}
)

// Object is a JSON Schema for an object with these properties, for modules writing tools.
func Object(properties map[string]any, required ...string) map[string]any {
	return object(properties, required...)
}

// optional is an argument that can be left out to keep a value, or sent as null to clear it.
type optional[T any] struct {
	Set   bool
	Value *T
}

func (o *optional[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	if string(data) == "null" {
		o.Value = nil
		return nil
	}
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	o.Value = &v

	return nil
}

// setOptional sets a field when its argument was sent, converting the value; null clears it.
func setOptional[T, U any](o optional[T], field **U, convert func(T) U) {
	if !o.Set {
		return
	}
	if o.Value == nil {
		*field = nil
		return
	}
	v := convert(*o.Value)
	*field = &v
}

func same[T any](v T) T { return v }
