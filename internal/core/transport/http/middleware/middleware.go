package core_http_middleware

import "slices"

import "net/http"

type Middleware func(next http.Handler) http.Handler

func ChainMiddlewares(h http.Handler, m ...Middleware) http.Handler {
	if len(m) == 0 {
		return h
	}

	for _, v := range slices.Backward(m) {
		h = v(h)
	}

	return h
}
