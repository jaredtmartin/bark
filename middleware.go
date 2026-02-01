package bark

import (
	"bytes"
	"net/http"

	"github.com/jaredtmartin/bolt-go"
)

type responseBuffer struct {
	http.ResponseWriter
	status int
	buf    bytes.Buffer
}
type Layout func(w http.ResponseWriter, r *http.Request, content bolt.Element) bolt.Element

func (r *responseBuffer) WriteHeader(code int) {
	r.status = code
}

func (r *responseBuffer) Write(b []byte) (int, error) {
	return r.buf.Write(b)
}

func Middleware(next http.Handler, layout Layout) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := &responseBuffer{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(buf, r)
		if r.Header.Get("HX-Request") != "true" {
			if buf.status != http.StatusOK {
				layout(w, r, ErrorNotification(buf.buf.String())).Send(w)
				return
			}
			if w.Header().Get("HX-Success") != "" {
				layout(w, r, SuccessNotification(buf.buf.String())).Send(w)
				return
			}
			if w.Header().Get("HX-Warning") != "" {
				layout(w, r, WarningNotification(buf.buf.String())).Send(w)
				return
			}
			if w.Header().Get("HX-Info") != "" {
				layout(w, r, InfoNotification(buf.buf.String())).Send(w)
				return
			}
		}
		w.WriteHeader(buf.status)
		w.Write(buf.buf.Bytes())
	})
}
