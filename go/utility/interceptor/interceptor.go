package interceptor

import (
	"fmt"
	"net/http"

	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
)

func HttpAdapterWithMiddlewares(mux http.Handler) *httpadapter.HandlerAdapterV2 {
	return httpadapter.NewV2(accessLogMiddleware(mux))
}

func accessLogMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("[ACCESS] %s %s\n", r.Method, r.URL.Path)
		h.ServeHTTP(w, r)
	})
}
