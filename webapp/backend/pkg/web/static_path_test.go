package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	mock_config "github.com/analogj/scrutiny/webapp/backend/pkg/config/mock"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// A request for a file outside the frontend directory must look the same whether or not that file exists.
func TestStaticRoute_DoesNotRevealFilesOutsideFrontend(t *testing.T) {
	gin.SetMode(gin.TestMode)
	root := t.TempDir()
	frontend := filepath.Join(root, "frontend")
	require.NoError(t, os.Mkdir(frontend, 0o755))
	for name, content := range map[string]string{
		filepath.Join(root, "secret.txt"):    "secret",
		filepath.Join(frontend, indexFile):   "index page",
		filepath.Join(frontend, "script.js"): "script",
	} {
		require.NoError(t, os.WriteFile(name, []byte(content), 0o600))
	}

	cfg := mock_config.NewMockInterface(gomock.NewController(t))
	cfg.EXPECT().GetString("web.listen.basepath").Return("").AnyTimes()
	cfg.EXPECT().GetString("web.src.frontend.path").Return(frontend).AnyTimes()
	cfg.EXPECT().GetBool("web.metrics.enabled").Return(true).AnyTimes()
	cfg.EXPECT().GetBool("web.zfs.allow_pool_modifications").Return(true).AnyTimes()
	r := gin.New()
	(&AppEngine{Config: cfg}).registerRoutes(r, logrus.NewEntry(logrus.New()))

	get := func(path string) (int, string) {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w.Code, w.Body.String()
	}

	code, body := get("/web/script.js")
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "script", body)

	for _, dir := range []string{"/web/../", "/web/%2e%2e%2f", "/web/a/../../", "/web/" + root + "/"} {
		existsCode, existsBody := get(dir + "secret.txt")
		missingCode, missingBody := get(dir + "missing.txt")
		require.Equal(t, missingCode, existsCode, dir)
		require.Equal(t, missingBody, existsBody, dir)
		require.NotContains(t, existsBody, "secret", dir)
	}
}
