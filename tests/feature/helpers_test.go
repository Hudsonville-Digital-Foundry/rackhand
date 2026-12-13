package feature_test

import (
	"net/url"
	"strconv"

	"go.laravel.com/laraveltest"
)

func form(pairs ...string) url.Values {
	values := url.Values{}
	for i := 0; i+1 < len(pairs); i += 2 {
		values.Set(pairs[i], pairs[i+1])
	}

	return values
}

func laravelEnv(env map[string]string) laraveltest.Option {
	return laraveltest.Env(env)
}

func itoa(id int64) string { return strconv.FormatInt(id, 10) }
