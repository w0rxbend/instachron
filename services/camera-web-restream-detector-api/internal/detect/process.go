package detect

import (
	"sync"
	"sync/atomic"
	"time"
)

const detectEveryN = 15

// streamPolicy chooses when to refresh detections and which boxes to draw.
// The session and the tensors stay on Detector.
type streamPolicy struct {
	det *Detector

	lastDetsMu sync.RWMutex
	lastDets   []Detection

	frameIn    atomic.Int64
	frameDet   atomic.Int64
	lastLog    atomic.Int64
	frameCount atomic.Int64
}

// Process runs inference and annotation for one frame.
// Inference runs on every Nth frame to refresh detections; every frame is
// annotated with the most recent detections so bounding boxes are always visible.
func (p *streamPolicy) Process(jpeg []byte, push func([]byte)) {
	n := p.frameCount.Add(1)
	p.frameIn.Add(1)

	// Refresh detections on every Nth frame (non-blocking — skip if already running).
	if n%detectEveryN == 0 && p.det.mu.TryLock() {
		dets, err := p.det.inferenceOnly(jpeg)
		p.det.mu.Unlock()
		if err != nil {
			p.det.logger.Printf("detect: inference error: %v", err)
		} else {
			if len(dets) > 0 {
				p.frameDet.Add(1)
			}
			p.lastDetsMu.Lock()
			p.lastDets = dets
			p.lastDetsMu.Unlock()
		}
	}

	// Annotate every frame with the latest known detections.
	p.lastDetsMu.RLock()
	dets := p.lastDets
	p.lastDetsMu.RUnlock()

	annotated, err := p.det.annotateJPEG(jpeg, dets)
	if err != nil {
		p.det.logger.Printf("detect: annotate error: %v", err)
		push(jpeg)
	} else {
		push(annotated)
	}
	p.logStats()
}

// logStats prints a summary line every 10 seconds.
func (p *streamPolicy) logStats() {
	now := time.Now().UnixNano()
	last := p.lastLog.Load()
	if now-last < int64(10*time.Second) {
		return
	}
	if !p.lastLog.CompareAndSwap(last, now) {
		return
	}
	in := p.frameIn.Load()
	det := p.frameDet.Load()
	p.det.logger.Printf("detect stats: %d frames annotated, %d inference runs with detections (every %dth frame, conf_threshold=%.2f)",
		in, det, detectEveryN, p.det.cfg.ConfThreshold)
}
