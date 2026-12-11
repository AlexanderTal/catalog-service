package rprocessor

import (
	"github.com/gorilla/mux"

	"github.com/AlexanderTal/catalog-service/internal/pkg/http/httph"
)

func middlewaresToGorilla(middlewares []httph.Middleware) []mux.MiddlewareFunc {
	out := make([]mux.MiddlewareFunc, 0, len(middlewares))
	for _, mw := range middlewares {
		out = append(out, mux.MiddlewareFunc(mw))
	}
	return out
}
