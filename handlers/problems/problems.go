// Package problems turns what actions report into responses.
package problems

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"rackhand/actions"
)

// Response answers a failed action: a mistake in the form goes back to its field, and a record
// that doesn't exist is a 404.
func Response(err error) *web.Response {
	if problem, ok := actions.AsProblem(err); ok {
		return web.Invalid(problem.Field, problem.Message)
	}
	if db.IsNotFound(err) || errors.Is(err, actions.ErrNotFound) {
		return web.Abort(http.StatusNotFound)
	}

	return web.Fail(err)
}

// Find reads the record a path parameter names, or answers 404.
func Find[T any](r *web.Request, param string, find func(context.Context, int64) (T, error)) (T, *web.Response) {
	id, err := r.PathInt(param)
	if err != nil {
		var zero T
		return zero, web.Abort(http.StatusNotFound)
	}
	record, err := find(r, id)
	if err != nil {
		return record, Response(err)
	}

	return record, nil
}
