package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"
)

// segmentLayout publishes one segment: temp file, rename, sidecar, latest link.
// The back pointer reaches the path helpers that stay on Local.
type segmentLayout struct {
	local *Local
}

// errNotLocalSegment is returned when a *PendingSegment reaches Local without
// having been created by Local.BeginSegment, so its paths are unknown.
var errNotLocalSegment = errors.New("storage: pending segment was not created by Local")

type countingFile struct {
	*os.File
	n atomic.Int64
}

func (f *countingFile) Write(p []byte) (int, error) {
	n, err := f.File.Write(p)
	f.n.Add(int64(n))
	return n, err
}

func (f *countingFile) BytesWritten() int64 {
	return f.n.Load()
}

func (s *segmentLayout) BeginSegment(ctx context.Context, cameraID string, start time.Time, outputFPS, timelapseFactor int) (*PendingSegment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(s.local.cameraDir(cameraID), 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(s.local.tmpDir(), 0o755); err != nil {
		return nil, err
	}

	fileName := fmt.Sprintf("%s_%d.mp4", start.UTC().Format("20060102T150405Z"), start.UnixNano())
	tmpPath := filepath.Join(s.local.tmpDir(), fmt.Sprintf("camera-%s-%s.tmp", safeName(cameraID), fileName))
	finalPath := filepath.Join(s.local.cameraDir(cameraID), fileName)

	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}

	return &PendingSegment{
		Info: SegmentInfo{
			CameraID:        cameraID,
			FileName:        fileName,
			StartedAt:       start.UTC(),
			TimelapseFactor: timelapseFactor,
			OutputFPS:       outputFPS,
			RelativePath:    filepath.ToSlash(filepath.Join("camera-"+safeName(cameraID), fileName)),
		},
		// The writer remembers where the temporary file lives and where it has to
		// end up, so CompleteSegment and DiscardSegment can recover both paths.
		Writer: &localSegmentWriter{
			SegmentWriter: &countingFile{File: f},
			tmpPath:       tmpPath,
			finalPath:     finalPath,
		},
	}, nil
}

func (s *segmentLayout) CompleteSegment(ctx context.Context, segment *PendingSegment, end time.Time) (SegmentInfo, error) {
	if err := ctx.Err(); err != nil {
		return SegmentInfo{}, err
	}
	w, ok := segment.Writer.(*localSegmentWriter)
	if !ok {
		return SegmentInfo{}, errNotLocalSegment
	}
	info := segment.Info
	info.EndedAt = end.UTC()
	info.RawDurationSec = end.Sub(info.StartedAt).Seconds()
	info.SizeBytes = w.BytesWritten()

	if err := os.Rename(w.tmpPath, w.finalPath); err != nil {
		return SegmentInfo{}, err
	}
	if stat, err := os.Stat(w.finalPath); err == nil {
		info.SizeBytes = stat.Size()
	}
	if err := s.commitSegment(info, w.finalPath); err != nil {
		return SegmentInfo{}, err
	}
	_ = os.Remove(filepath.Join(s.local.cameraDir(info.CameraID), "latest.mp4"))
	_ = os.Symlink(info.FileName, filepath.Join(s.local.cameraDir(info.CameraID), "latest.mp4"))
	return info, nil
}

func (s *segmentLayout) DiscardSegment(ctx context.Context, segment *PendingSegment) error {
	if segment == nil {
		return nil
	}
	w, ok := segment.Writer.(*localSegmentWriter)
	if !ok {
		return errNotLocalSegment
	}
	_ = segment.Writer.Close()
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Remove(w.tmpPath)
}

// commitSegment writes the sidecar. If that write fails, the renamed mp4 is
// removed so List and Prune do not leave an invisible file behind. The temp
// path is already gone, so DiscardSegment cannot clean this up.
func (s *segmentLayout) commitSegment(info SegmentInfo, finalPath string) error {
	if err := s.writeMetadata(info); err != nil {
		if rmErr := os.Remove(finalPath); rmErr != nil {
			return errors.Join(err, fmt.Errorf("remove segment %s: %w", finalPath, rmErr))
		}
		return err
	}
	return nil
}

func (s *segmentLayout) writeMetadata(info SegmentInfo) error {
	b, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(s.local.cameraDir(info.CameraID), info.FileName+".json"), b, 0o644)
}

// localSegmentWriter is the writer handed out by BeginSegment. It wraps the
// counting file with the two paths the completion and discard paths need.
type localSegmentWriter struct {
	SegmentWriter
	tmpPath   string
	finalPath string
}
