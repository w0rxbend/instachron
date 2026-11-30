package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"
)

func TestLocalCompleteListAndOpen(t *testing.T) {
	store := NewLocal(t.TempDir())
	ctx := context.Background()
	start := time.Unix(100, 0).UTC()

	seg, err := store.BeginSegment(ctx, "7", start, 10, 10)
	if err != nil {
		t.Fatalf("BeginSegment returned error: %v", err)
	}
	if _, err := seg.Writer.Write([]byte("mp4")); err != nil {
		t.Fatalf("write segment: %v", err)
	}
	if err := seg.Writer.Close(); err != nil {
		t.Fatalf("close segment: %v", err)
	}
	info, err := store.CompleteSegment(ctx, seg, start.Add(time.Minute))
	if err != nil {
		t.Fatalf("CompleteSegment returned error: %v", err)
	}

	files, err := store.List(ctx, ListFilter{CameraID: "7"})
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(files) != 1 || files[0].FileName != info.FileName {
		t.Fatalf("files = %#v, want completed file", files)
	}

	f, _, err := store.Open(ctx, "7", info.FileName)
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer func() { _ = f.Close() }()
}

func TestCompleteSegmentPublishesTheOnDiskLayout(t *testing.T) {
	root := t.TempDir()
	store := NewLocal(root)
	ctx := context.Background()
	start := time.Unix(1_700_000_000, 0).UTC()

	seg, err := store.BeginSegment(ctx, "7", start, 10, 10)
	if err != nil {
		t.Fatalf("BeginSegment returned error: %v", err)
	}
	if _, err := seg.Writer.Write([]byte("mp4")); err != nil {
		t.Fatalf("write segment: %v", err)
	}
	if err := seg.Writer.Close(); err != nil {
		t.Fatalf("close segment: %v", err)
	}
	info, err := store.CompleteSegment(ctx, seg, start.Add(time.Minute))
	if err != nil {
		t.Fatalf("CompleteSegment returned error: %v", err)
	}

	namePattern := regexp.MustCompile(`^[0-9]{8}T[0-9]{6}Z_[0-9]+\.mp4$`)
	if !namePattern.MatchString(info.FileName) {
		t.Fatalf("FileName = %q, want UTC stamp plus unix nano", info.FileName)
	}

	tmpPath := filepath.Join(root, ".tmp", fmt.Sprintf("camera-%s-%s.tmp", safeName("7"), info.FileName))
	if _, err := os.Stat(tmpPath); !os.IsNotExist(err) {
		t.Fatalf("temp stat = %v, want not exist", err)
	}

	cameraDir := filepath.Join(root, "camera-"+safeName("7"))
	mp4 := filepath.Join(cameraDir, info.FileName)
	if _, err := os.Stat(mp4); err != nil {
		t.Fatalf("mp4 stat: %v", err)
	}

	sidecar, err := os.ReadFile(filepath.Join(cameraDir, info.FileName+".json"))
	if err != nil {
		t.Fatalf("read sidecar: %v", err)
	}
	var meta map[string]any
	if err := json.Unmarshal(sidecar, &meta); err != nil {
		t.Fatalf("sidecar json: %v", err)
	}
	if _, ok := meta["download_url"]; ok {
		t.Fatalf("sidecar = %s, want no download_url", sidecar)
	}

	target, err := os.Readlink(filepath.Join(cameraDir, "latest.mp4"))
	if err != nil {
		t.Fatalf("read latest.mp4: %v", err)
	}
	if target != info.FileName {
		t.Fatalf("latest.mp4 -> %q, want %q", target, info.FileName)
	}

	files, err := store.List(ctx, ListFilter{CameraID: "7"})
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	for _, file := range files {
		if file.FileName == "latest.mp4" {
			t.Fatalf("List returned latest.mp4: %#v", files)
		}
	}
}

func TestCompleteSegmentRemovesFileWhenMetadataWriteFails(t *testing.T) {
	store := NewLocal(t.TempDir())
	ctx := context.Background()
	start := time.Unix(100, 0).UTC()

	seg, err := store.BeginSegment(ctx, "7", start, 10, 10)
	if err != nil {
		t.Fatalf("BeginSegment returned error: %v", err)
	}
	if err := seg.Writer.Close(); err != nil {
		t.Fatalf("close segment: %v", err)
	}
	sidecar := filepath.Join(store.cameraDir("7"), seg.Info.FileName+".json")
	if err := os.Mkdir(sidecar, 0o755); err != nil {
		t.Fatalf("block sidecar: %v", err)
	}

	if _, err := store.CompleteSegment(ctx, seg, start.Add(time.Minute)); err == nil {
		t.Fatal("CompleteSegment returned nil, want metadata error")
	}
	mp4 := filepath.Join(store.cameraDir("7"), seg.Info.FileName)
	if _, err := os.Stat(mp4); !os.IsNotExist(err) {
		t.Fatalf("mp4 stat = %v, want not exist", err)
	}
	latest := filepath.Join(store.cameraDir("7"), "latest.mp4")
	if _, err := os.Stat(latest); !os.IsNotExist(err) {
		t.Fatalf("latest.mp4 stat = %v, want not exist", err)
	}
	files, err := store.List(ctx, ListFilter{CameraID: "7"})
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(files) != 0 {
		t.Fatalf("files = %#v, want none", files)
	}
}
