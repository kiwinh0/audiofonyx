package acquisition

import "time"

const (
	speedWindow  = 3 * time.Second
	speedMinimum = 300 * time.Millisecond
)

type speedSample struct {
	at    time.Time
	bytes int64
}

// speedMeter measures the bytes per second of the last moments of a download.
type speedMeter struct {
	samples []speedSample
}

// add records how much has arrived and returns the speed, or 0 while it is too
// soon to tell.
func (s *speedMeter) add(at time.Time, bytes int64) int64 {
	if n := len(s.samples); n > 0 && bytes < s.samples[n-1].bytes {
		s.samples = s.samples[:0] // Another file, or the same one from the start.
	}
	s.samples = append(s.samples, speedSample{at, bytes})
	for len(s.samples) > 2 && at.Sub(s.samples[0].at) > speedWindow {
		s.samples = s.samples[1:]
	}
	elapsed := at.Sub(s.samples[0].at)
	if elapsed < speedMinimum {
		return 0
	}
	return int64(float64(bytes-s.samples[0].bytes) / elapsed.Seconds())
}
