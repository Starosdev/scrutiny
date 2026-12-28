package middleware

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

// countingBody is an endless request body that records how much of it was read.
type countingBody struct{ read int64 }

func (b *countingBody) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'a'
	}
	b.read += int64(len(p))
	return len(p), nil
}

func (b *countingBody) Close() error { return nil }

// loggedRouter registers the logger before the body limit, as registerMiddleware does.
func loggedRouter(level logrus.Level, limit int64) (*gin.Engine, *bytes.Buffer) {
	gin.SetMode(gin.TestMode)
	out := &bytes.Buffer{}
	logger := logrus.New()
	logger.SetOutput(out)
	logger.SetLevel(level)

	r := gin.New()
	r.Use(LoggerMiddleware(logrus.NewEntry(logger)))
	r.Use(BodyLimitMiddleware(limit))
	echo := func(c *gin.Context) {
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.String(http.StatusBadRequest, err.Error())
			return
		}
		c.String(http.StatusOK, "reply-"+string(body))
	}
	r.POST("/api/unread", func(c *gin.Context) { c.Status(http.StatusUnauthorized) })
	for _, path := range []string{"/api/device", "/api/auth/login", "/api/health/notify", "/api/settings", "/api/settings/tokens", "/base/api/settings/notify-urls", "/api/devices/export"} {
		r.POST(path, echo)
	}
	return r, out
}

func TestLogger_DoesNotReadBodyPastLimit(t *testing.T) {
	for _, level := range []logrus.Level{logrus.InfoLevel, logrus.DebugLevel} {
		r, _ := loggedRouter(level, 1024)

		for path, maxRead := range map[string]int64{"/api/unread": 0, "/api/device": 4096} {
			body := &countingBody{}
			req := httptest.NewRequest(http.MethodPost, path, body)
			req.ContentLength = -1
			r.ServeHTTP(httptest.NewRecorder(), req)
			require.LessOrEqual(t, body.read, maxRead, "%s at %s", path, level)
		}

		body := &countingBody{}
		req := httptest.NewRequest(http.MethodPost, "/api/device", body)
		req.ContentLength = 1 << 30
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		require.Equal(t, http.StatusRequestEntityTooLarge, w.Code)
		require.Zero(t, body.read)
	}
}

func TestLogger_DebugLogsBodies(t *testing.T) {
	r, out := loggedRouter(logrus.DebugLevel, 1024)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/device", strings.NewReader("payload")))
	require.Equal(t, "reply-payload", w.Body.String())
	require.Contains(t, out.String(), "bodyType=request")
	require.Contains(t, out.String(), "reply-payload")

	r, out = loggedRouter(logrus.InfoLevel, 1024)
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/device", strings.NewReader("payload")))
	require.NotContains(t, out.String(), "payload")
}

func TestLogger_DebugOmitsSecretBodies(t *testing.T) {
	for _, path := range []string{"/api/auth/login", "/api/health/notify", "/api/settings", "/api/settings/tokens", "/base/api/settings/notify-urls", "/api/devices/export"} {
		r, out := loggedRouter(logrus.DebugLevel, 1024)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, strings.NewReader("hunter2")))
		require.Equal(t, "reply-hunter2", w.Body.String())
		require.Contains(t, out.String(), path)
		require.NotContains(t, out.String(), "hunter2", path)
	}
}
