package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/user"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/e2b-dev/infra/packages/envd/internal/execcontext"
	"github.com/e2b-dev/infra/packages/envd/internal/utils"
)

func TestGetFilesContentDisposition(t *testing.T) {
	t.Parallel()

	currentUser, err := user.Current()
	require.NoError(t, err)

	tests := []struct {
		name             string
		filename         string
		expectedFilename string
	}{
		{
			name:             "simple filename",
			filename:         "test.txt",
			expectedFilename: "test.txt",
		},
		{
			name:             "filename with extension",
			filename:         "presentation.pptx",
			expectedFilename: "presentation.pptx",
		},
		{
			name:             "filename with multiple dots",
			filename:         "archive.tar.gz",
			expectedFilename: "archive.tar.gz",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Create a temp directory and file
			tempDir := t.TempDir()
			tempFile := filepath.Join(tempDir, tt.filename)
			err := os.WriteFile(tempFile, []byte("test content"), 0o644)
			require.NoError(t, err)

			// Create test API
			logger := zerolog.Nop()
			defaults := &execcontext.Defaults{
				EnvVars: utils.NewMap[string, string](),
				User:    currentUser.Username,
			}
			api := New(&logger, defaults, nil, false)

			// Create request and response recorder
			req := httptest.NewRequest(http.MethodGet, "/files?path="+tempFile, nil)
			w := httptest.NewRecorder()

			// Call the handler
			params := GetFilesParams{
				Path:     &tempFile,
				Username: &currentUser.Username,
			}
			api.GetFiles(w, req, params)

			// Check response
			resp := w.Result()
			defer resp.Body.Close()

			assert.Equal(t, http.StatusOK, resp.StatusCode)

			// Verify Content-Disposition header
			contentDisposition := resp.Header.Get("Content-Disposition")
			expectedHeader := `attachment; filename="` + tt.expectedFilename + `"`
			assert.Equal(t, expectedHeader, contentDisposition, "Content-Disposition header should be set with correct filename")
		})
	}
}

func TestGetFilesContentDispositionWithNestedPath(t *testing.T) {
	t.Parallel()

	currentUser, err := user.Current()
	require.NoError(t, err)

	// Create a temp directory with nested structure
	tempDir := t.TempDir()
	nestedDir := filepath.Join(tempDir, "subdir", "another")
	err = os.MkdirAll(nestedDir, 0o755)
	require.NoError(t, err)

	filename := "document.pdf"
	tempFile := filepath.Join(nestedDir, filename)
	err = os.WriteFile(tempFile, []byte("test content"), 0o644)
	require.NoError(t, err)

	// Create test API
	logger := zerolog.Nop()
	defaults := &execcontext.Defaults{
		EnvVars: utils.NewMap[string, string](),
		User:    currentUser.Username,
	}
	api := New(&logger, defaults, nil, false)

	// Create request and response recorder
	req := httptest.NewRequest(http.MethodGet, "/files?path="+tempFile, nil)
	w := httptest.NewRecorder()

	// Call the handler
	params := GetFilesParams{
		Path:     &tempFile,
		Username: &currentUser.Username,
	}
	api.GetFiles(w, req, params)

	// Check response
	resp := w.Result()
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Verify Content-Disposition header uses only the base filename, not the full path
	contentDisposition := resp.Header.Get("Content-Disposition")
	expectedHeader := `attachment; filename="document.pdf"`
	assert.Equal(t, expectedHeader, contentDisposition, "Content-Disposition should contain only the filename, not the path")
}
