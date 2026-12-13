// Package actions is everything that changes the lab, shared by handlers and AI tools, so a change
// made in the app and one made by Claude follow the same rules and land in the same audit log.
package actions

import (
	"errors"
	"strings"
)

// Problem is a mistake in what someone asked for, tied to the field it's about.
type Problem struct {
	Field   string
	Message string
}

func (p *Problem) Error() string { return p.Message }

var ErrNotFound = errors.New("not found")

// AsProblem returns the problem behind err, if it is one.
func AsProblem(err error) (*Problem, bool) {
	return errors.AsType[*Problem](err)
}

// blankNil trims s and turns an empty string into nil.
func blankNil(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}
