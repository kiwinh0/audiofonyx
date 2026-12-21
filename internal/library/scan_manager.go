package library

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/kiwinho/audiofonyx/internal/settings"
)

const (
	ScanStateIdle    = "idle"
	ScanStateRunning = "running"
	ScanStateDone    = "done"
	ScanStateFailed  = "failed"
)

const scanStatusSetting = "library.scan_status"

// ScanStatus is the API-facing state of the most recent scan.
type ScanStatus struct {
	State      string     `json:"state"`
	StartedAt  *time.Time `json:"started_at,omitempty"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	ScanReport
	Error string `json:"error,omitempty"`
}

// ScanManager serializes scans and exposes their status.
type ScanManager struct {
	mu       sync.Mutex
	ctx      context.Context
	scanner  *Scanner
	dirs     *DirectoryStore
	status   ScanStatus
	settings *settings.Store
}

func NewScanManager(ctx context.Context, scanner *Scanner, dirs *DirectoryStore) *ScanManager {
	manager := &ScanManager{
		ctx:      ctx,
		scanner:  scanner,
		dirs:     dirs,
		settings: settings.New(scanner.db),
		status:   ScanStatus{State: ScanStateIdle},
	}
	manager.restoreStatus()
	return manager
}

func (m *ScanManager) restoreStatus() {
	raw, ok, err := m.settings.Get(context.Background(), scanStatusSetting)
	if err != nil || !ok {
		return
	}
	var saved ScanStatus
	if err := json.Unmarshal([]byte(raw), &saved); err != nil {
		return
	}
	if saved.State == ScanStateRunning {
		saved.State = ScanStateFailed
		saved.Error = "el escaneo se interrumpió al reiniciar el servidor"
		finished := time.Now().UTC()
		saved.FinishedAt = &finished
		m.status = saved
		m.persistStatus()
		return
	}
	m.status = saved
}

func (m *ScanManager) persistStatus() {
	data, err := json.Marshal(m.status)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = m.settings.Set(ctx, scanStatusSetting, string(data))
}

// Status returns a copy of the current scan status.
func (m *ScanManager) Status() ScanStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status
}

// Start begins a scan in the background. It returns the newly-running status.
func (m *ScanManager) Start() (ScanStatus, error) {
	m.mu.Lock()
	if m.status.State == ScanStateRunning {
		status := m.status
		m.mu.Unlock()
		return status, ErrScanInProgress
	}
	started := time.Now().UTC()
	m.status = ScanStatus{State: ScanStateRunning, StartedAt: &started}
	status := m.status
	m.persistStatus()
	m.mu.Unlock()

	go m.run(started)
	return status, nil
}

func (m *ScanManager) run(started time.Time) {
	entries, err := m.dirs.Get(m.ctx)
	var dirs []string
	if err == nil {
		dirs = AllPaths(entries)
	}
	report := ScanReport{}
	if err == nil && len(dirs) == 0 {
		err = errors.New("no library directories configured")
	}
	if err == nil {
		report, err = m.scanner.Scan(m.ctx, dirs)
	}
	finished := time.Now().UTC()

	m.mu.Lock()
	defer m.mu.Unlock()
	status := ScanStatus{
		State:      ScanStateDone,
		StartedAt:  &started,
		FinishedAt: &finished,
		ScanReport: report,
	}
	if err != nil {
		status.State = ScanStateFailed
		status.Error = err.Error()
	}
	m.status = status
	m.persistStatus()
}

// RescanTrack re-reads one track from disk (metadata, hash, fingerprint) and
// returns its track id. It is used after editing tags or fixing a file.
func (m *ScanManager) RescanTrack(ctx context.Context, id string) (string, error) {
	track, err := NewStore(m.scanner.db).Track(ctx, id)
	if err != nil {
		return "", err
	}
	return m.scanner.IndexFile(ctx, track.FilePath)
}
