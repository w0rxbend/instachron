package app

import (
	"time"

	"github.com/w0rxbend/instachron/services/camera-web-api/internal/ipcclient"
	"github.com/w0rxbend/instachron/services/camera-web-api/internal/rotation"
	"github.com/w0rxbend/instachron/shared/livefeed"
	"github.com/w0rxbend/instachron/shared/streamproto"
)

// ingress turns IPC frames into registry updates and proxy publishes.
// Run keeps HTTP and TCP. This type does not listen.
type ingress struct {
	rot         *rotation.Config
	registry    *livefeed.Registry
	broadcaster *livefeed.Broadcaster
	seqs        map[streamproto.CameraID]uint64
}

func newIngress(rot *rotation.Config, registry *livefeed.Registry, broadcaster *livefeed.Broadcaster) *ingress {
	return &ingress{
		rot:         rot,
		registry:    registry,
		broadcaster: broadcaster,
		seqs:        make(map[streamproto.CameraID]uint64),
	}
}

func (in *ingress) Handler() ipcclient.Handler {
	return ipcclient.Handler{
		OnFrame:      in.OnFrame,
		OnOffline:    in.OnOffline,
		OnDisconnect: in.OnDisconnect,
	}
}

func (in *ingress) OnFrame(cameraID streamproto.CameraID, jpeg []byte) {
	id := cameraID.String()
	if angle := in.rot.Get(id); !angle.IsZero() {
		jpeg = rotation.Apply(jpeg, angle)
	}
	in.registry.Push(id, jpeg)

	in.seqs[cameraID]++
	in.broadcaster.Publish(streamproto.Frame{
		Timestamp: time.Now(),
		Sequence:  in.seqs[cameraID],
		CameraID:  cameraID,
		Payload:   jpeg,
	})
}

func (in *ingress) OnOffline(cameraID streamproto.CameraID) {
	in.registry.MarkOffline(cameraID.String())
}

func (in *ingress) OnDisconnect() {
	in.registry.MarkAllOffline()
}
