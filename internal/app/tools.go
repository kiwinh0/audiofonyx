package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kiwinho/audiofonyx/internal/database"
	"github.com/kiwinho/audiofonyx/internal/settings"
	"github.com/kiwinho/audiofonyx/internal/toolchain"
)

// PrepareTools initializes the toolchain in the real persistent data directory.
// The native installer invokes this command as the service user before starting
// Audiofonyx, so the web process sees exactly the same active tool versions.
func PrepareTools(ctx context.Context, dataDir string) (toolchain.DoctorReport, error) {
	if err := os.MkdirAll(dataDir, 0o750); err != nil {
		return toolchain.DoctorReport{}, fmt.Errorf("create data directory: %w", err)
	}
	db, err := database.Open(ctx, filepath.Join(dataDir, "audiofonyx.db"))
	if err != nil {
		return toolchain.DoctorReport{}, fmt.Errorf("open toolchain database: %w", err)
	}
	defer func() { _ = db.Close() }()
	manager, err := toolchain.New(ctx, toolchain.Config{Settings: settings.New(db.DB), DataDir: dataDir})
	if err != nil {
		return toolchain.DoctorReport{}, err
	}
	return manager.PrepareRecommended(ctx)
}
