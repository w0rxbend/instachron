package app

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/w0rxbend/instachron/services/camera-web-api/internal/rotation"
	"github.com/w0rxbend/instachron/shared/livefeed"
	"github.com/w0rxbend/instachron/shared/streamproto"
)

func TestIngressPublishesIPCFramesInOrder(t *testing.T) {
	rot, _, err := rotation.Load(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil {
		t.Fatalf("load rotation: %v", err)
	}
	registry := livefeed.NewRegistry()
	broadcaster := livefeed.NewBroadcaster()
	in := newIngress(rot, registry, broadcaster)

	frames, unsubscribe := broadcaster.Subscribe()
	defer unsubscribe()

	payload := []byte{0xFF, 0xD8, 0x11, 0x22, 0xFF, 0xD9}
	id := streamproto.CameraID(7)
	in.OnFrame(id, payload)
	in.OnFrame(id, payload)

	first := <-frames
	second := <-frames
	if first.Sequence != 1 || second.Sequence != 2 {
		t.Fatalf("sequences = %d then %d, want 1 then 2", first.Sequence, second.Sequence)
	}
	if first.CameraID != id || second.CameraID != id {
		t.Fatalf("camera ids = %v and %v, want %v", first.CameraID, second.CameraID, id)
	}
	if !bytes.Equal(first.Payload, payload) || !bytes.Equal(second.Payload, payload) {
		t.Fatal("zero angle replaced the payload bytes")
	}

	hub := registry.Lookup(id.String())
	if hub == nil || !hub.Online() {
		t.Fatal("published frame did not mark the camera online")
	}
	if !bytes.Equal(hub.LatestFrame(), payload) {
		t.Fatal("registry payload differs from the IPC bytes")
	}

	in.OnOffline(id)
	if hub.Online() {
		t.Fatal("OnOffline left the camera online")
	}

	in.OnFrame(id, payload)
	if !hub.Online() {
		t.Fatal("a later frame did not mark the camera online")
	}
	in.OnDisconnect()
	if hub.Online() {
		t.Fatal("OnDisconnect left the camera online")
	}
}
