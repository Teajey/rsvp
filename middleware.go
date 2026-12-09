package rsvp

import (
	"net/http"
)

type Adapter struct {
	Config Config
}

func (a Adapter) AdaptFunc(next func(w ResponseWriter, r *http.Request) Body) http.HandlerFunc {
	logger := a.Config.getLogger()
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		err := Write(rw, r, a.Config, HandlerFunc(next))
		if err != nil {
			logger.Error("rsvp failed to write a response", "error", err)
			return
		}
	})
}

func (a Adapter) Adapt(next Handler) http.Handler {
	return a.AdaptFunc(next.ServeHTTP)
}
