package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Local is the on-disk recording store. Listing and pruning stay here.
// Publishing a segment lives on the embedded segmentLayout.
type Local struct {
	root string
	segmentLayout
}

func NewLocal(root string) *Local {
	l := &Local{root: root}
	l.local = l
	return l
}

func (l *Local) Prune(ctx context.Context, cameraID string, keep int) error {
	if keep <= 0 {
		return nil
	}
	files, err := l.List(ctx, ListFilter{CameraID: cameraID})
	if err != nil {
		return err
	}
	if len(files) <= keep {
		return nil
	}
	sort.Slice(files, func(i, j int) bool {
		return files[i].StartedAt.Before(files[j].StartedAt)
	})
	for _, info := range files[:len(files)-keep] {
		if err := ctx.Err(); err != nil {
			return err
		}
		base := filepath.Join(l.cameraDir(cameraID), info.FileName)
		_ = os.Remove(base)
		_ = os.Remove(base + ".json")
	}
	return nil
}

func (l *Local) List(ctx context.Context, filter ListFilter) ([]SegmentInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	cameraIDs := []string{filter.CameraID}
	if filter.CameraID == "" {
		var err error
		cameraIDs, err = l.Cameras(ctx)
		if err != nil {
			return nil, err
		}
	}

	var out []SegmentInfo
	for _, id := range cameraIDs {
		entries, err := os.ReadDir(l.cameraDir(id))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if !isSegmentFile(e.Name(), e.IsDir()) {
				continue
			}
			info, err := l.readMetadata(id, e.Name())
			if err != nil {
				continue
			}
			if !filter.From.IsZero() && info.StartedAt.Before(filter.From) {
				continue
			}
			if !filter.To.IsZero() && info.StartedAt.After(filter.To) {
				continue
			}
			out = append(out, info)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].StartedAt.After(out[j].StartedAt)
	})
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

func (l *Local) Open(ctx context.Context, cameraID, fileName string) (ReadSeekCloser, SegmentInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, SegmentInfo{}, err
	}
	if !validFileName(fileName) {
		return nil, SegmentInfo{}, fs.ErrInvalid
	}
	info, err := l.readMetadata(cameraID, fileName)
	if err != nil {
		return nil, SegmentInfo{}, err
	}
	f, err := os.Open(filepath.Join(l.cameraDir(cameraID), fileName))
	if err != nil {
		return nil, SegmentInfo{}, err
	}
	return f, info, nil
}

func (l *Local) UsageBytes(ctx context.Context) (int64, error) {
	var total int64
	err := filepath.WalkDir(l.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !isSegmentFile(d.Name(), d.IsDir()) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		total += info.Size()
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	return total, err
}

func (l *Local) Cameras(ctx context.Context) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(l.root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "camera-") {
			ids = append(ids, strings.TrimPrefix(e.Name(), "camera-"))
		}
	}
	sort.Strings(ids)
	return ids, nil
}

func (l *Local) readMetadata(cameraID, fileName string) (SegmentInfo, error) {
	b, err := os.ReadFile(filepath.Join(l.cameraDir(cameraID), fileName+".json"))
	if err != nil {
		return SegmentInfo{}, err
	}
	var info SegmentInfo
	if err := json.Unmarshal(b, &info); err != nil {
		return SegmentInfo{}, err
	}
	info.DownloadURL = fmt.Sprintf("/videos/%s/%s", info.CameraID, info.FileName)
	return info, nil
}

func (l *Local) cameraDir(cameraID string) string {
	return filepath.Join(l.root, "camera-"+safeName(cameraID))
}

func (l *Local) tmpDir() string {
	return filepath.Join(l.root, ".tmp")
}

func safeName(v string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		if r >= 'a' && r <= 'z' {
			return r
		}
		if r >= 'A' && r <= 'Z' {
			return r
		}
		if r == '-' || r == '_' {
			return r
		}
		return '-'
	}, v)
}

func validFileName(v string) bool {
	return v != "" && !strings.Contains(v, "/") && !strings.Contains(v, "\\") && strings.HasSuffix(v, ".mp4")
}

// isSegmentFile reports whether a directory entry is a finished recording.
// "latest.mp4" is excluded because it is a symlink pointing at the newest
// segment, so counting it would report the same recording twice.
func isSegmentFile(name string, isDir bool) bool {
	return !isDir && strings.HasSuffix(name, ".mp4") && name != "latest.mp4"
}
