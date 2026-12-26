// Package tollbooth_httprouter provides rate-limiting middleware for httprouter.
package tollbooth_httprouter

import (
	"net/http"

	"github.com/didip/tollbooth/v9"
	"github.com/didip/tollbooth/v9/limiter"
	"github.com/julienschmidt/httprouter"
)

// LimitHandler wraps handler so that requests are rate-limited with lmt.
func LimitHandler(handler httprouter.Handle, lmt *limiter.Limiter) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
		httpError := tollbooth.LimitByRequest(lmt, w, r)
		if httpError == nil {
			handler(w, r, ps)
			return
		}

		lmt.ExecOnLimitReached(w, r)
		if lmt.GetOverrideDefaultResponseWriter() {
			return
		}
		w.Header().Add("Content-Type", lmt.GetMessageContentType())
		w.WriteHeader(httpError.StatusCode)
		w.Write([]byte(httpError.Message))
	}
}
