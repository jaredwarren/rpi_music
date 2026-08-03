package downloader

import (
	"context"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jaredwarren/rpi_music/log"
	"github.com/kkdai/youtube/v2"
	"github.com/stretchr/testify/require"
)

// skipIfNoYtDlp skips the test if the yt-dlp executable is not in PATH.
// These tests are integration tests that require yt-dlp to be installed.
func skipIfNoYtDlp(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath(DefaultYtDlpBinary); err != nil {
		t.Skipf("skipping: %s not found in PATH: %v", DefaultYtDlpBinary, err)
	}
}

func TestDownloadThumb(t *testing.T) {
	skipIfNoYtDlp(t)

	thumbDir := t.TempDir()
	v := NewYoutubeDLDownloader(&YoutubeDLConfig{ThumbRoot: thumbDir})
	thumb, err := v.DownloadThumb(&youtube.Video{
		ID: "https://youtu.be/ZJocdnMvTYs",
	})

	require.NoError(t, err)
	require.True(t, strings.HasPrefix(thumb, thumbDir), "thumb path should be under temp dir")
	require.Contains(t, thumb, "Could_Have_Been_Me")
	require.Contains(t, thumb, ".webp")
}

func TestDownloadVideo(t *testing.T) {
	skipIfNoYtDlp(t)

	songDir := t.TempDir()
	v := NewYoutubeDLDownloader(&YoutubeDLConfig{SongRoot: songDir})
	ctx := context.Background()

	f, vv, err := v.DownloadVideo(ctx, "https://youtu.be/ZJocdnMvTYs", log.NewNoOpLogger())

	require.NoError(t, err)
	require.NotNil(t, vv, "DownloadVideo returned nil video without error")
	require.True(t, strings.HasPrefix(f, songDir), "path should be under temp dir")
	require.Contains(t, filepath.Base(f), "Could_Have_Been_Me")
	require.Equal(t, "Could Have Been Me", vv.Title)
}

type recordHandler struct {
	records []slog.Record
}

func (h *recordHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return true
}

func (h *recordHandler) Handle(ctx context.Context, r slog.Record) error {
	h.records = append(h.records, r)
	return nil
}

func (h *recordHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}

func (h *recordHandler) WithGroup(name string) slog.Handler {
	return h
}

func TestGetVideoFilename_VerboseLogging(t *testing.T) {
	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "fake-ytdl")
	scriptContent := "#!/bin/sh\necho \"standard error output\" >&2\nexit 1\n"
	err := os.WriteFile(scriptPath, []byte(scriptContent), 0o755)
	require.NoError(t, err)

	handler := &recordHandler{}
	logger := slog.New(handler)

	v := NewYoutubeDLDownloader(&YoutubeDLConfig{
		SongRoot: tmpDir,
		Binary:   scriptPath,
	})

	_, err = v.GetVideoFilename(context.Background(), "test-video-id", logger)
	require.Error(t, err)

	require.Len(t, handler.records, 1)
	record := handler.records[0]
	require.Equal(t, slog.LevelError, record.Level)
	require.Equal(t, "GetVideoFilename failed", record.Message)

	// Extract attributes
	attrs := make(map[string]any)
	record.Attrs(func(attr slog.Attr) bool {
		attrs[attr.Key] = attr.Value.Any()
		return true
	})

	require.Equal(t, "test-video-id", attrs["videoID"])
	require.Equal(t, scriptPath, attrs["command"])
	require.Contains(t, attrs["stderr"], "standard error output")
	require.Error(t, attrs["err"].(error))
}

func TestEnsureYtDlpAvailable_ForceDocker(t *testing.T) {
	cfg := &YoutubeDLConfig{
		ForceDocker: true,
	}
	v := NewYoutubeDLDownloader(cfg)
	err := v.EnsureAvailable()
	if err == nil {
		require.True(t, cfg.useDocker)
	} else {
		require.Contains(t, err.Error(), "docker")
	}
}
