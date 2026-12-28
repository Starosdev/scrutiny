package middleware

import (
	"bytes"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"io"
	"math"
	"net/http"
	"os"
	"strings"
	"time"
)

// Middleware based on https://github.com/toorop/gin-logrus/blob/master/logger.go
// Body recording based on
// - https://github.com/gin-gonic/gin/issues/1363
// - https://stackoverflow.com/questions/38501325/how-to-log-response-body-in-gin

// 2016-09-27 09:38:21.541541811 +0200 CEST
// 127.0.0.1 - frank [10/Oct/2000:13:55:36 -0700]
// "GET /apache_pb.gif HTTP/1.0" 200 2326
// "http://www.example.com/start.html"
// "Mozilla/4.08 [en] (Win98; I ;Nav)"

var timeFormat = "02/Jan/2006:15:04:05 -0700"

// Logger is the logrus logger handler
func LoggerMiddleware(logger *logrus.Entry) gin.HandlerFunc {

	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	return func(c *gin.Context) {
		// other handler can change c.Path so:
		path := c.Request.URL.Path
		// Bodies are copied as they are read, never ahead of BodyLimitMiddleware.
		var reqBody, respBody *bytes.Buffer
		if logger.Logger.IsLevelEnabled(logrus.DebugLevel) && shouldLogBodies(path) {
			reqBody, respBody = &bytes.Buffer{}, &bytes.Buffer{}
			if c.Request.Body != nil {
				c.Request.Body = &requestBodyLogReader{ReadCloser: c.Request.Body, body: reqBody}
			}
			c.Writer = &responseBodyLogWriter{body: respBody, ResponseWriter: c.Writer}
		}
		c.Set("LOGGER", logger)
		start := time.Now()
		c.Next()
		latency := int(math.Ceil(float64(time.Since(start).Nanoseconds()) / 1000000.0))
		statusCode := c.Writer.Status()
		clientIP := c.ClientIP()
		clientUserAgent := c.Request.UserAgent()
		referer := c.Request.Referer()
		respLength := c.Writer.Size()
		if respLength < 0 {
			respLength = 0
		}

		entry := logger.WithFields(logrus.Fields{
			"hostname":   hostname,
			"statusCode": statusCode,
			"latency":    latency, // time to process
			"clientIP":   clientIP,
			"method":     c.Request.Method,
			"path":       path,
			"referer":    referer,
			"respLength": respLength,
			"userAgent":  clientUserAgent,
		})

		//nolint:gocritic // fixed access-log format; %q would change the quoting/escaping
		msg := fmt.Sprintf("%s - %s [%s] \"%s %s\" %d %d \"%s\" \"%s\" (%dms)", clientIP, hostname, time.Now().Format(timeFormat), c.Request.Method, path, statusCode, respLength, referer, clientUserAgent, latency)
		logRequestResult(c, entry, msg, statusCode)
		if respBody != nil {
			if reqBody.Len() > 0 {
				entry.WithField("bodyType", "request").Debugln(reqBody.String())
			}
			entry.WithField("bodyType", "response").Debugln(respBody.String())
		}
	}
}

// shouldLogBodies reports whether debug logging may include the bodies for path. The auth, health and
// settings routes carry passwords, tokens and notification URLs, also in their error responses. An
// export is large, and the logging writer would hide the write deadline the handler has to extend.
func shouldLogBodies(path string) bool {
	return strings.Contains(path, "/api/") &&
		!strings.Contains(path, "/api/auth/") &&
		!strings.Contains(path, "/api/health/") &&
		!strings.Contains(path, "/api/settings") &&
		!strings.Contains(path, "/api/devices/export")
}

// logRequestResult logs the request at the level appropriate for its status code, or logs the
// private gin errors when present.
func logRequestResult(c *gin.Context, entry *logrus.Entry, msg string, statusCode int) {
	if len(c.Errors) > 0 {
		entry.Error(c.Errors.ByType(gin.ErrorTypePrivate).String())
		return
	}
	switch {
	case statusCode >= http.StatusInternalServerError:
		entry.Error(msg)
	case statusCode >= http.StatusBadRequest:
		entry.Warn(msg)
	default:
		entry.Info(msg)
	}
}

// Response Logging

type responseBodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w responseBodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// Request Logging

type requestBodyLogReader struct {
	io.ReadCloser
	body *bytes.Buffer
}

func (r *requestBodyLogReader) Read(p []byte) (int, error) {
	n, err := r.ReadCloser.Read(p)
	r.body.Write(p[:n])
	return n, err
}
