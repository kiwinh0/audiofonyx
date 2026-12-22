package acquisition

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Timing describes a measured phase of one attempt, without titles, URLs,
// credentials or tool output. The integer attempt is one-based.
type Timing struct {
	Phase      string `json:"phase"`
	Provider   string `json:"provider,omitempty"`
	Attempt    int    `json:"attempt"`
	DurationMS int64  `json:"duration_ms"`
	Outcome    string `json:"outcome,omitempty"`
}

const timingPrefix = "audiofonyx-timing-v1:"

func decodeTiming(message string) *Timing {
	raw, ok := strings.CutPrefix(message, timingPrefix)
	if !ok {
		return nil
	}
	var result Timing
	if json.Unmarshal([]byte(raw), &result) != nil || result.Attempt < 1 || result.DurationMS < 0 || result.Phase == "" {
		return nil
	}
	return &result
}

func (m *Manager) recordTiming(ctx context.Context, job Wanted, phase, provider string, elapsed time.Duration, err error) {
	outcome := "completed"
	if ctx.Err() != nil {
		outcome = "interrupted"
	} else if errors.Is(err, errYTMusicSearchTimeout) {
		outcome = "timed_out"
	} else if errors.Is(err, errYTMusicSearchIncomplete) {
		outcome = "incomplete"
	} else if err != nil {
		outcome = "failed"
	}
	timing := Timing{Phase: phase, Provider: provider, Attempt: job.Attempts + 1, DurationMS: max(0, elapsed.Milliseconds()), Outcome: outcome}
	m.logger.Debug("acquisition timing", "wanted_id", job.ID, "phase", timing.Phase,
		"provider", timing.Provider, "attempt", timing.Attempt, "duration_ms", timing.DurationMS, "outcome", timing.Outcome)
	if ctx.Err() != nil {
		return
	} // The timeout path records a separate event on the live job context.
	if data, err := json.Marshal(timing); err == nil {
		_ = m.store.AddEvent(ctx, job.ID, job.State, timingPrefix+string(data))
	}
}

func timingMessage(timing *Timing) string {
	phase := map[string]string{
		"queue_wait": "Espera en cola", "tools": "Preparación de herramientas", "provider_search": "Búsqueda",
		"resolve_url": "Resolución de URL", "download": "Descarga y preparación de audio", "probe": "Verificación de audio",
		"tagging": "Etiquetas", "import": "Importación", "attempt_timeout": "Intento agotado",
	}[timing.Phase]
	if phase == "" {
		phase = "Tiempo de adquisición"
	}
	if timing.Provider != "" {
		phase += " (" + timing.Provider + ")"
	}
	return fmt.Sprintf("%s: %d ms", phase, timing.DurationMS)
}
