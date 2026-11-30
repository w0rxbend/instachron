package recorder

import (
	"context"
	"log"
	"time"

	"github.com/w0rxbend/instachron/services/camera-recorder/internal/metrics"
	"github.com/w0rxbend/instachron/services/camera-recorder/internal/storage"
)

// segmentSession opens, finishes, and discards one camera's recording files.
// Camera keeps the frame loop and calls these methods. It is not embedded, so
// the methods are not promoted onto Camera.
type segmentSession struct {
	idText     string
	cfg        Config
	store      storage.Store
	metrics    *metrics.Metrics
	logger     *log.Logger
	newEncoder EncoderFactory
}

type activeSegment struct {
	pending      *storage.PendingSegment
	encoder      Encoder
	startedAt    time.Time
	lastRecorded time.Time
}

// openSegment starts a new recording. ctx cancels the store call that creates the
// file; finalizeCtx belongs to the encoder and to the cleanup that runs when the
// encoder fails to start, neither of which should be cut short by shutdown.
func (s *segmentSession) openSegment(ctx, finalizeCtx context.Context, start time.Time) (*activeSegment, error) {
	pending, err := s.store.BeginSegment(ctx, s.idText, start, s.cfg.OutputFPS, s.cfg.TimelapseFactor)
	if err != nil {
		return nil, err
	}
	encCfg := s.cfg.FFmpeg
	encCfg.OutputFPS = s.cfg.OutputFPS
	enc, err := s.newEncoder(finalizeCtx, encCfg, pending.Writer)
	if err != nil {
		_ = s.store.DiscardSegment(finalizeCtx, pending)
		return nil, err
	}
	s.metrics.IncActiveEncoders()
	s.logger.Printf("camera-recorder camera=%s started segment %s", s.idText, pending.Info.FileName)
	return &activeSegment{pending: pending, encoder: enc, startedAt: start, lastRecorded: start}, nil
}

// finishSegment shuts the encoder down cleanly and hands the finished file to
// the store, which renames it into place and writes its metadata. If any step
// fails the half-written file is thrown away instead of being published.
func (s *segmentSession) finishSegment(ctx context.Context, seg *activeSegment) {
	if seg == nil {
		return
	}
	s.metrics.DecActiveEncoders()
	if err := seg.encoder.Close(); err != nil {
		s.abortSegment(ctx, seg, "finalize encoder", err)
		return
	}
	if err := seg.pending.Writer.Close(); err != nil {
		s.abortSegment(ctx, seg, "close segment writer", err)
		return
	}
	info, err := s.store.CompleteSegment(ctx, seg.pending, seg.lastRecorded)
	if err != nil {
		s.abortSegment(ctx, seg, "complete segment", err)
		return
	}
	s.metrics.IncSegmentCompleted(s.idText)
	if err := s.store.Prune(ctx, s.idText, s.cfg.KeepFilesPerCamera); err != nil {
		s.logger.Printf("camera-recorder camera=%s prune: %v", s.idText, err)
	}
	s.logger.Printf("camera-recorder camera=%s completed %s size=%d", s.idText, info.FileName, info.SizeBytes)
}

// discardSegment throws a segment away: the encoder is killed rather than asked
// to finish, and the temporary file is deleted. Used when the recording is known
// to be broken, so waiting for ffmpeg to flush would gain nothing.
func (s *segmentSession) discardSegment(ctx context.Context, seg *activeSegment) {
	if seg == nil {
		return
	}
	s.metrics.DecActiveEncoders()
	seg.encoder.Kill()
	_ = s.store.DiscardSegment(ctx, seg.pending)
}

// abortSegment records that finishing a segment failed at the named stage and
// deletes the temporary file. stage appears verbatim in the log line, so it
// should read as a short description of what was being attempted.
func (s *segmentSession) abortSegment(ctx context.Context, seg *activeSegment, stage string, err error) {
	s.metrics.IncEncoderError()
	s.logger.Printf("camera-recorder camera=%s %s: %v", s.idText, stage, err)
	_ = s.store.DiscardSegment(ctx, seg.pending)
}
