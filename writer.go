package timeout

import (
	"bytes"
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/gin-gonic/gin"
)

type TimeoutWriter struct {
	gin.ResponseWriter
	// header
	h http.Header
	// body
	body           *bytes.Buffer
	TimeoutOptions // TimeoutOptions in options.go

	code        int
	mu          sync.Mutex
	timedOut    atomic.Bool
	wroteHeader atomic.Bool
	size        atomic.Int64
}

// newTimeoutWriter creates a TimeoutWriter with the default options,
// then applies opts to it.
func newTimeoutWriter(w gin.ResponseWriter, body *bytes.Buffer, opts ...Option) *TimeoutWriter {
	tw := &TimeoutWriter{
		body:           body,
		ResponseWriter: w,
		h:              make(http.Header),
		TimeoutOptions: defaultOptions,
	}

	// defaultResponse is a pointer shared by all middlewares and options may modify it,
	// so every TimeoutWriter needs its own copy.
	resp := *defaultResponse
	tw.Response = &resp

	for _, opt := range opts {
		opt(tw)
	}

	if tw.Response == nil {
		tw.Response = defaultResponse
	}
	return tw
}

func (tw *TimeoutWriter) Write(b []byte) (int, error) {
	tw.mu.Lock()
	defer tw.mu.Unlock()
	if tw.timedOut.Load() {
		return 0, nil
	}
	tw.size.Add(int64(len(b)))
	return tw.body.Write(b)
}

// WriteString must be buffered like Write. Without it, the embedded
// gin.ResponseWriter would send s to the client directly.
func (tw *TimeoutWriter) WriteString(s string) (int, error) {
	tw.mu.Lock()
	defer tw.mu.Unlock()
	if tw.timedOut.Load() {
		return 0, nil
	}
	tw.size.Add(int64(len(s)))
	return tw.body.WriteString(s)
}

func (tw *TimeoutWriter) WriteHeader(code int) {
	tw.mu.Lock()
	defer tw.mu.Unlock()
	if tw.timedOut.Load() {
		return
	}
	tw.writeHeader(code)
}

func (tw *TimeoutWriter) writeHeader(code int) {
	tw.wroteHeader.Store(true)
	tw.code = code
}

func (tw *TimeoutWriter) WriteHeaderNow() {}

// Flush is a no-op, the response is buffered until the handler finishes.
func (tw *TimeoutWriter) Flush() {}

// Written returns true if the response body was already written to the buffer.
func (tw *TimeoutWriter) Written() bool {
	return tw.size.Load() > 0
}

func (tw *TimeoutWriter) Header() http.Header {
	return tw.h
}

func (tw *TimeoutWriter) Size() int {
	return int(tw.size.Load())
}

func (tw *TimeoutWriter) Status() int {
	if tw.code == 0 || !tw.wroteHeader.Load() {
		return tw.ResponseWriter.Status()
	}
	return tw.code
}
