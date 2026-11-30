# Deep review: splits

Next action: change only `services/camera-web-restream-detector-api/internal/app/run.go`. Delete the `ctx.Done` goroutine that calls `det.Destroy`. `defer det.Destroy()` so it runs after `livefeed.Serve` returns. Do not add a file. Do not move a type. Then run:

```sh
cd services/camera-web-restream-detector-api && GOWORK=off go test ./...
```

This file is the handoff. It is not a big-bang move. One change, then the matching test command, then stop.

## How to use this file

1. Do the numbered sequence in [Target package tree](#target-package-tree). One change per number. A later number is not permission to start early.
2. Confirmed highs are the only tasks. Each has one heading below. Three CameraID headings are one change. Two Detector headings are not two extracts.
3. Med and low findings are a backlog. Do not implement them. Refuted findings are not tasks. Unverified highs: none. Do not invent one.
4. Do not edit `IMPROVEMENTS_PLAN.md`. Do not add a process, a bus, or a `go.mod` for a proxy framework. Do not merge `frameipc`, `streamproto`, `protocol`, or HTTP multipart.
5. Test from the module directory. CI sets `GOWORK: off` in `.github/workflows/ci.yml` and then runs `cd "$module" && go test ./...`. `just test` from the repo root walks modules the same way but does not set `GOWORK=off`, so a missing `replace` can pass. Prefer `cd <module> && GOWORK=off go test ./...`. Never use `go test ./...` from the repo root: `go.work` is not a module, and that command runs no packages. README's `go test ./services/tcp-camera-backend/...` is workspace mode. It is not the CI command.

Review bar for every change, from the five-axis rubric. Approve only if the change improves health and the bytes below stay:

- Correctness: behavior lists in each task still hold. Edge path included, not only the happy path.
- Readability: the extract removes a second reason to edit the old type. A move that only relocates the same mix is not done.
- Architecture: no new service. Dependencies point at the leaf, not back at the proxy codec.
- Security: this pass does not widen a trust boundary. Path and argv guards are backlog.
- Performance: no image-math rewrite. No benchmark claim without a number this review does not have.

Checkpoint after tasks 1–3, after task 4, after tasks 5–7, and after tasks 8–9. Each checkpoint: the module test command is green, `gofmt -l` is empty on touched Go files, and `cd <module> && GOWORK=off go mod tidy` does not change `go.mod`. Docker image build is part of task 4 and task 5 only, because those add a module CI copies by path.

Scope: a task that cannot compile in a smaller slice stays one commit. Do not add a wrapper just to shrink the diff.

## Invariants that must stay

From `README.md` and `IMPROVEMENTS_PLAN.md`. The plan's port numbers drifted. The README table is the live one. Do not "correct" either file in these changes.

ESP32 TCP stays in `services/tcp-camera-backend/internal/protocol`. README "Client-server protocol":

- JPGD magic `0x4A504744`. 16-byte header, then 4-byte camera id, then JPEG. `ParseDeviceHeader` reads that id.
- Legacy JPGS magic `0x4A504753`. No camera-id bytes. `DefaultCameraID` is 0.
- Big-endian `uint32`. Payload length is exact. Disconnect is normal. Sequence and `millis()` stop at the publisher. They are not wall-clock time and they do not cross the Unix socket.

Unix IPC stays `shared/frameipc`. Magic `0xAA` `0xBB`. `KindFrame` `0x01`. `KindOffline` `0x02`. Camera id is `uint32` big-endian at header bytes 3:7. Socket default `/tmp/instachron/frames.sock`.

Proxy TCP stays `shared/streamproto`. README "Internal restream protocol" and plan Phase 1: magic `MJPG`, version 1, 32-byte header, camera id at bytes 16:20. Plan text, keep the meaning not the old ports: "THIS TCP PROTOCOL IS NOT FOR CAMERA CLIENTS, CAMERA CLIENT uses `shared/frameipc`". "IT SHOULD BE INDEPENDENT AND NOT TIED TO CAMERA CLIENTS." `streamproto` does not import `frameipc`. Do not fold JPGD or the 11-byte IPC header into `streamproto.Frame`.

`ReadFrame` ignores flags and `headerLen` on purpose (`streamproto.go` lines 110–111). `WriteFrame` still writes flags 0 and header length 32. Do not add `context.Context` to `ReadFrame` or `WriteFrame`. Cancel stays the TCP write deadline and the upstream conn close.

HTTP multipart stays the browser open host. Plan Phase 8 invariant:

```text
proxy-to-proxy transport = TCP framed JPEG
client-facing transport = HTTP multipart/x-mixed-replace
```

Routes that must keep working: `GET /`, `GET /cameras`, `GET /cameras/{id}/snapshot`, `GET /cameras/{id}/stream` as `multipart/x-mixed-replace`. `livefeed.Info` JSON is `id`, `index`, `online`, `rotation`. Recorder `GET /videos/...` is a different model. Do not unify it with `livefeed.Info`.

`camera-web-api` reads `frameipc`, may rotate, then builds a new `streamproto.Frame` with `time.Now` and a local sequence. Do not call `livefeed.Serve` from that process. `Serve` assumes a `streamproto` TCP upstream. Calling it drops rotation, the local sequence, and `APIOptions` `CreateOnSubscribe` and `LogSubscribers`.

Plan listen `0.0.0.0` is for the camera protocol. Do not change that in this pass. Host publish of HTTP ports is backlog `host-http-bind`, not a task.

`dropchan` is not on every live path. `Hub.Push` drops the newest frame. `Broadcaster.Publish` drops the oldest. Do not merge those types. Do not point `Hub` at `dropchan` in this pass. Do not move `Broadcaster` into `streamproto`.

Recorder on-disk names stay. `{UTC 20060102T150405Z}_{UnixNano}.mp4`. Temp `{root}/.tmp/camera-{safeName}-{fileName}.tmp`. Final `{root}/camera-{safeName}/{fileName}`. Sidecar `{fileName}.json`. `latest.mp4` is a symlink to the file name. `isSegmentFile` excludes `latest.mp4`. `DownloadURL` is set only in `readMetadata`, never in the sidecar. Do not change `safeName`, `validFileName`, or segment file names.

`Detector` numeric paths stay: `letterbox`, `toTensor`, `parseOutput`, `nms`, `Annotate`. `detectEveryN` stays 15. `initORT` stays `sync.Once`. Only the first `OrtLibPath` is used. Do not move `draw.go` into a `go 1.22.5` module. `services/camera-web-restream-detector-api` is `go 1.25.0`. Do not bump `go.work` off `go 1.22.5`.

Dashboard stays Nuxt Vue. Do not rewrite it as React, MUI, TanStack, `features/`, or Suspense. Keep `streamUrl(cam.id)` on the live image. Keep oklch tokens, mono labels, and hairline chrome. No dashboard test runner exists.

Already one reason each. Do not split them: `Sessions` map, `Encoder` plus `EncoderFactory`, ffmpeg argv in `ffmpeg.go`, recorder `Config`, recorder `Run` wiring, `apiServer`, `shouldKeep` as a function, `letterbox` / `parseOutput` / `Annotate` files, the four proxy `Run` functions that only call `livefeed.Serve`, `protocol.Header`, `server.ListenAndServe` / `handleConnection` / `readFrame`.

`ParseCameraID` has no caller. Move it with `CameraID`. Do not delete it. Do not start calling it from HTTP. That is backlog `http-camera-id`.

## Context map

Names below are the ones already in the repo. Do not add a context.

Core: live multi-camera JPEG. One frame in, one JPEG out to whoever is attached.

Supporting:

- Device ingest. `tcp-camera-backend` `internal/protocol`. Open host for the ESP32. Published language: JPGD and legacy JPGS.
- Camera IPC. `shared/frameipc`. Open host for `camera-web-api` and `ffmpeg-streamer`. Published language: 11-byte header.
- Proxy TCP. `shared/streamproto`. Open host for proxy-to-proxy and for `camera-recorder`. Published language: 32-byte `MJPG`. Conformists: the four restream processes, `camera-recorder`.
- Browser HTTP. `shared/livefeed` `Registry`, `Hub`, `Info`, `NewCameraAPI`, plus `shared/mjpeg` as the multipart writer. Open host. Id in this language is a decimal string.
- Rotation. `camera-web-api` `internal/rotation`. Sits on the IPC-to-proxy bridge only.
- Enhancer, upscaler, detector. Each is a supporting context behind `livefeed.Serve`. Detector is its own context: `detect.Detector.Process` pushes JPEG bytes only. COCO names stay inside `detect`.
- Recorder storage. Separate model: `camera_id` string and MP4 segments. Conformist to `streamproto.Frame` on the way in. Not conformist to `livefeed.Info`.
- `ffmpeg-streamer`. Supporting. Reads `frameipc`. Never writes an `MJPG` frame. RTMP is outside these splits.
- Dashboard. Fourth language (`Camera` with seed, loc, signal, `string` id). It does not read `livefeed.Info`. Not a Go package split.

Generic, already one job: `envconf`, `dropchan`, `imageutil` (encode and Lanczos cap), `mjpeg`, `webui`, ffmpeg as a subprocess, ONNX Runtime inside the detector module, local disk under the recorder root.

Relationships that must stay:

- Separate ways: `streamproto` does not import `frameipc`, `mjpeg`, or `livefeed`. `FrameSource` is the seam so the wire package does not import the camera model.
- Shared kernel, wrong owner today: `streamproto.CameraID`. `frameipc`, `protocol.Header`, and `ffmpeg-streamer` use it. `ffmpeg-streamer` never speaks `MJPG`. With `GOWORK=off`, `shared/frameipc/go.mod` still requires `streamproto`, so a codec-only edit fails the camera-client build. The fix is a leaf module, not another bus.
- Customer-supplier inside one process: `camera-web-api` translates `frameipc.Frame` into `streamproto.Frame`. The translation is lossy on purpose.
- Conformist: proxies and recorder consume `streamproto` as it is. They do not get a copy of the header layout.
- Anticorruption: detector and enhancer do not leak ONNX or gift types onto the JPEG push.

`Hub` and `Broadcaster` are not one model. `Hub` drops the newest `[]byte` (buffer 8). `Broadcaster` uses `dropchan` on `streamproto.Frame` (buffer 2). Do not merge them.

Processes in `docker-compose.yml` and modules in `go.work` are the topology. Stay a modular monolith.

## Target package tree

Current shape, only the nodes these tasks touch:

```text
go.work                         go 1.22.5, shared/* and services/*
shared/streamproto              CameraID + Writer + Reader + TCPServer
shared/frameipc                 imports streamproto for CameraID
shared/imageutil                LooksLikeJPEG + EncodeJPEG + CapResolution
shared/livefeed                 Hub, Registry, Info, Broadcaster, Serve
services/camera-recorder/internal/recorder/camera.go
services/camera-recorder/internal/storage/local.go
services/camera-web-api/internal/app/run.go
services/camera-web-restream-detector-api/internal/detect/detector.go
services/camera-web-restream-detector-api/internal/app/run.go
dashboard/app.vue
dashboard/components/CameraTile.vue
```

After the sequence, not before:

```text
shared/cameraid                 CameraID, String, ParseCameraID. No other import.
shared/streamproto              type CameraID = cameraid.CameraID. MJPG codec stays.
shared/frameipc                 imports cameraid, not streamproto
shared/jpegsniff                LooksLikeJPEG only. No require.
shared/imageutil                EncodeJPEG and CapResolution only
services/camera-recorder/internal/storage/segment.go
services/camera-recorder/internal/recorder/segment.go
services/camera-web-api/internal/app/ingress.go
services/camera-web-restream-detector-api/internal/detect/process.go
dashboard/components/CameraGrid.vue
dashboard/components/CameraTileHud.vue
```

Do not also create `shared/restream`, `shared/livefeed/proxyfeed`, `detect/session.go`, or `detect/annotate.go` in this sequence. `proxyfeed` and `annotate.go` are later. `shared/restream` is refuted. `session.go` fights `process.go`.

Sequence. Times are for one agent who already has this file open.

1. Detector shutdown. About 20 minutes. Files: `internal/app/run.go` only. No new package. Blocks every Detector split.
2. Segment metadata orphan. About 40 minutes. `storage/local.go` plus one test. Blocks the Local extract. Same function as that extract, so the fix lands first.
3. TCP accept backoff. About 45 minutes. `shared/streamproto/tcpserver.go` only. Same module as step 4's alias file, different file. Do not put them in one change.

Checkpoint A. Three module test commands from those tasks. No new `go.mod`.

4. CameraID leaf. About 1 hour, two green commits inside one task. Commit A: add `shared/cameraid`, alias in `streamproto`, `require` plus `replace`, `go.work` line, `COPY shared/cameraid` in every Dockerfile that already copies `streamproto`. Commit B: point `frameipc`, `tcp-camera-backend`, and `ffmpeg-streamer` at `cameraid` and drop their `streamproto` require. This one task covers headings `camera-id-kernel`, `camera-id-in-mjpeg-codec`, and `cameraid-in-streamproto`. Do not do it three times.

Checkpoint B. `GOWORK=off` tests for `shared/cameraid`, `shared/streamproto`, `shared/frameipc`, `services/tcp-camera-backend`, `services/ffmpeg-streamer`, `services/camera-web-api`. `go.mod` tidy. Image build only if Docker is available. A missing `COPY` fails that build and nothing else.

5. JPEG sniff leaf. About 45 minutes. One commit. `shared/jpegsniff`. No wrapper left in `imageutil`. Independent of step 4, but both edit `go.work` and Dockerfiles. Do step 4 first.

Checkpoint C. `shared/jpegsniff`, `shared/imageutil`, `services/tcp-camera-backend`, `services/camera-recorder`.

6. Local publish extract. About 1 hour. After step 2, so `commitSegment` moves with `CompleteSegment`. New `storage/segment.go`.
7. Camera segment extract. About 90 minutes. After step 6 only to keep the recorder review small. Different files. New `recorder/segment.go`. Update `segment_test.go` in the same change.

Checkpoint D. `cd services/camera-recorder && GOWORK=off go test ./...`.

8. `camera-web-api` ingress extract. About 45 minutes. New `internal/app/ingress.go`. Do not call `livefeed.Serve`.
9. Detector stream-policy extract. About 1 hour. After step 1 is already merged. New `detect/process.go`. Do not add `session.go`. Do not move `annotateJPEG` in this change.

Checkpoint E. Detector module tests and `camera-web-api` module tests. Neither has a `Run` test. Green means existing tests still pass, not that `Process` was executed.

10. `CameraGrid.vue`. About 40 minutes. After the Go work so a UI diff is not mixed in.
11. `CameraTileHud.vue`. About 40 minutes. After step 10. Different component. Do not do the focus-pane histogram.

Checkpoint F. No `npm test` script. `cd dashboard && npm run build` if `node_modules` is already present. This review did not install it.

Parallel only if two agents do not touch the same module. Safe pairs: step 2 with step 1, step 8 with step 7 after step 6. Not safe: step 4 with step 3, step 4 with step 5, step 9 with step 1, any backlog item with these tasks.

## Confirmed findings

### detector-session-owner

Smell: Large Class. Two goroutines own one ORT session. `Destroy` takes no mutex. `inferenceOnly` uses the session and both tensors under `mu`.

Evidence. `services/camera-web-restream-detector-api/internal/detect/detector.go` lines 58–77 and 288–291:

```go
type Detector struct {
	cfg          Config
	session      *ort.AdvancedSession
	inputTensor  *ort.Tensor[float32]
	outputTensor *ort.Tensor[float32]
	// ...
	mu           sync.Mutex // guards ORT session
	lastDetsMu   sync.RWMutex
	lastDets     []Detection
	frameCount   atomic.Int64
}

func (d *Detector) Destroy() {
	_ = d.session.Destroy()
	_ = d.inputTensor.Destroy()
	_ = d.outputTensor.Destroy()
}
```

`Process` (`detector.go` lines 307–314) calls `inferenceOnly` only inside `d.mu.TryLock()`, then always annotates. `inferenceOnly` (`detector.go` lines 358–372) says the caller must hold `d.mu`, then uses `d.inputTensor.GetData()`, `d.session.Run()`, and `d.outputTensor.GetData()`.

`services/camera-web-restream-detector-api/internal/app/run.go` lines 59–81:

```go
det, err := detect.New(cfg, logger)
// ...
if det != nil {
	go func() {
		<-ctx.Done()
		det.Destroy()
	}()
}
transform := func(f streamproto.Frame, push func([]byte)) {
	processor.Process(f.Payload, push)
}
return livefeed.Serve(ctx, serviceCfg, transform, logger)
```

`shared/livefeed/service.go` lines 47–51 and 89–98: `Serve` does not return until the upstream reader has stopped, so no `transform` is in flight after it returns. Callers rely on that. `services/camera-web-restream-upscaler-api/internal/app/run.go` line 71 is `defer pool.Close()` before `Serve` at line 79. The detector does the opposite.

The `tcpupstream` reader calls `onFrame` synchronously. The loop does not check `ctx` until `ReadFrame` returns. `Destroy` can run while `Process` is inside `inferenceOnly`.

Cost: same module, no `go.mod` change. About 20 minutes. The `defer` changes shutdown order so `Destroy` no longer overlaps `inferenceOnly`.

Steps:

1. Delete the goroutine at `run.go` lines 70–75.
2. When `det != nil`, `defer det.Destroy()` before `livefeed.Serve`. `defer` runs after `Serve` returns, including on error.
3. Leave `passthrough.Process` (`run.go` line 30) as `push(jpeg)` when `detect.New` fails. Do not `Destroy` a nil detector.
4. Stop. Do not add `session.go`. Do not move `session`, tensors, `inferenceOnly`, or `Destroy`. That extract is the opposite of `detector-session-wiring`. Do not write a `Process` test that calls `New`. CI has no ONNX shared library. `preprocess_test.go`, `postprocess_test.go`, and `classfilter_test.go` do not load a model. Leave them.

Files to add: none.

Behavior to preserve: `detectEveryN` stays 15. `TryLock` still skips inference when the session is busy and still does not block annotate. `Process` still pushes the original JPEG when `annotateJPEG` fails. `Destroy` still releases the session, then `inputTensor`, then `outputTensor`. `passthrough.Process` still pushes the input JPEG when `New` fails. `initORT` and the tensor shapes stay on `Detector`.

Test command:

```sh
cd services/camera-web-restream-detector-api && GOWORK=off go test ./...
```

Acceptance: `run.go` has no goroutine whose body is `det.Destroy`. `Destroy` is deferred around `Serve`. No new file. Existing detect tests pass. `Process` itself is still untested. That is known.

Dependencies: none. Blocks `detector-session-wiring`.

### segment-metadata-orphan

Smell: partial commit. `CompleteSegment` renames the mp4 into place, then `writeMetadata` can fail. `DiscardSegment` only removes the temp path. The finished mp4 is invisible to `List` and `Prune` never deletes it.

Evidence. `services/camera-recorder/internal/storage/local.go` lines 96–106 and 262–267:

```go
if err := os.Rename(w.tmpPath, w.finalPath); err != nil {
	return SegmentInfo{}, err
}
if stat, err := os.Stat(w.finalPath); err == nil {
	info.SizeBytes = stat.Size()
}
if err := l.writeMetadata(info); err != nil {
	return SegmentInfo{}, err
}
_ = os.Remove(filepath.Join(l.cameraDir(info.CameraID), "latest.mp4"))
_ = os.Symlink(info.FileName, filepath.Join(l.cameraDir(info.CameraID), "latest.mp4"))
```

`writeMetadata` is `os.WriteFile` of `info.FileName+".json"` (line 267). `DiscardSegment` (lines 110–122) returns `os.Remove(w.tmpPath)` and does not know `finalPath` after a successful rename. `List` (lines 176–178) `continue`s when `readMetadata` fails. `Prune` (lines 129–145) deletes only `List` results. `GET /videos` uses `store.List`.

`finishSegment` in `services/camera-recorder/internal/recorder/camera.go` lines 235–254 says a failed step throws the file away, then `abortSegment` calls `DiscardSegment`. After the rename, that discard does not see the mp4.

`services/camera-recorder/internal/storage/local_test.go` `TestLocalCompleteListAndOpen` covers the happy path only.

Cost: in place. About 40 minutes, including the test. No new production file.

Steps:

1. Extract `commitSegment` in `local.go`. Call it from `CompleteSegment` after the size stat and before the `latest.mp4` symlink.
2. On `writeMetadata` failure, `os.Remove(finalPath)` and return the metadata error. If `Remove` also fails, return one error that still contains the metadata error. `errcheck` in CI will reject a bare `_ = os.Remove` here. The existing `_ = os.Remove` of `latest.mp4` can stay.
3. Do not call `DiscardSegment` for this failure. The temp path is already gone.
4. Do not write the symlink when metadata failed.
5. Add a test in `local_test.go`. `BeginSegment`, close the writer, then make `WriteFile` of the sidecar fail before `CompleteSegment`. A directory at `{cameraDir}/{fileName}.json` does that, because the file name is already on `PendingSegment.Info`. Assert `CompleteSegment` returns an error, the `.mp4` is not on disk, and `List` is empty.

Files to add: none.

Behavior to preserve: happy-path rename, sidecar JSON, and `latest.mp4` symlink. Store still requires exactly one of `CompleteSegment` or `DiscardSegment` for a temp segment. Name layout stays. `DownloadURL` stays unset in the sidecar.

Test command:

```sh
cd services/camera-recorder && GOWORK=off go test ./internal/storage/
```

Acceptance: metadata failure leaves no `.mp4` and no new `latest.mp4`. Happy-path test still passes. `Prune` is unchanged.

Dependencies: none. Blocks `local-publish-protocol`.

### tcp-accept-stops-fanout

Smell: fatal accept on a non-cancel error. The first `Accept` error that is not cancellation returns from `Run`. The process stays up. The port stays bound. Nobody accepts.

Evidence. `shared/streamproto/tcpserver.go` lines 49–66:

```go
func (s *TCPServer) Run(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.cfg.ListenAddr)
	// ...
	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()
	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
```

`poll.FD.Accept` already retries `EINTR`, `EAGAIN`, and `ECONNABORTED`. What escapes includes `EMFILE` and `ENFILE`. `camera-web-api` `Run` and `livefeed.Serve` start `Run` in a goroutine and only log the error. Existing `serve` goroutines keep going. New downstream proxies sit in the listen backlog.

The device server already backs off. `services/tcp-camera-backend/internal/server/server.go` lines 28–37 and 94–127: `minAcceptBackoff` 5ms, `maxAcceptBackoff` 1s, `maxConsecutiveAcceptFailures` 64, double the pause, reset on success, return nil on `ctx.Err()`, return the last error after 64 failures. Do not import that package.

Cost: in place. About 45 minutes. No new file.

Steps:

1. Add `acceptWithBackoff` in `tcpserver.go`. Copy the numbers. Do not export them. Do not share a constant with the device server.
2. `Run` calls it instead of returning the first error. On `ctx` cancel, return nil. After 64 consecutive failures, return the error. A successful accept clears the streak.
3. Keep `MaxClients`, the write deadline, and `serve` as they are. `NewTCPServer` still treats a zero `WriteTimeout` as 2s.
4. Do not change callers to exit the process when `Run` returns. That is a different change.
5. No test exists for `TCPServer`. A loopback test that fills the process fd limit is not portable. Do not add one that depends on `EMFILE`. Leave the function covered by `go test` compiling the package.

Files to add: none.

Behavior to preserve: `Writer.WriteFrame` 32-byte `MJPG` header and raw JPEG. A client that misses `WriteTimeout` is still dropped. `streamproto` stays independent of `frameipc`. `FrameSource` stays. Cancel during accept still returns nil.

Test command:

```sh
cd shared/streamproto && GOWORK=off go test ./...
```

Acceptance: `Run` does not `return err` on the first non-cancel accept failure. The backoff numbers match the device server. No import of `tcp-camera-backend`.

Dependencies: none. Do not combine with the CameraID edit in `streamproto.go`.

### camera-id-kernel

Smell: Divergent Change. `CameraID`, `String`, and `ParseCameraID` live in the `MJPG` codec. The device parser, the Unix codec, and `ffmpeg-streamer` import that module for the type alone.

This heading is the task. `camera-id-in-mjpeg-codec` and `cameraid-in-streamproto` are the same change. Do not open a second or third diff.

Evidence. `shared/streamproto/streamproto.go` lines 138–168:

```go
// The underlying width is part of every wire format here and must not change:
// the TCP device protocol, the IPC protocol and the restream protocol all
// encode it as four big-endian bytes.
type CameraID uint32

func (id CameraID) String() string { return strconv.FormatUint(uint64(id), 10) }

func ParseCameraID(s string) (CameraID, error) {
	n, err := strconv.ParseUint(s, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid camera id %q: %w", s, err)
	}
	return CameraID(n), nil
}
```

`WriteFrame` line 74: `binary.BigEndian.PutUint32(hdr[16:20], uint32(f.CameraID))`. `ReadFrame` line 114: `CameraID(binary.BigEndian.Uint32(hdr[16:20]))`.

`shared/frameipc/frameipc.go` line 55: `CameraID streamproto.CameraID`. Line 66: `binary.BigEndian.PutUint32(hdr[3:7], uint32(m.CameraID))`. Line 91: `streamproto.CameraID(binary.BigEndian.Uint32(hdr[3:7]))`. `shared/frameipc/client.go` lines 26 and 28: `OnFrame` and `OnOffline` take `streamproto.CameraID`. `shared/frameipc/go.mod` requires `streamproto` and replaces `../streamproto`. That is the only require.

`services/tcp-camera-backend/internal/protocol/protocol.go` lines 13–23 and 59–60: `Header.CameraID` is `streamproto.CameraID`. `MagicLegacy` is `0x4A504753`. `MagicWithDevice` is `0x4A504744`. `DefaultCameraID` is 0. `ParseDeviceHeader` does `streamproto.CameraID(binary.BigEndian.Uint32(cameraIDBytes))` after `HeaderSize` 16. `tcp-camera-backend` does not use `streamproto.Frame`, `Writer`, or `TCPServer`. `go.mod` still requires `streamproto` (indirect today, lines 13 and 23).

`services/tcp-camera-backend/internal/publisher/publisher.go` lines 126–131 assign that id straight into `frameipc.Frame`. `internal/server/server.go` lines 41–42 and `internal/server/stats.go` line 24 use the same type.

`services/ffmpeg-streamer/internal/app/config.go` lines 27 and 45 store `streamproto.CameraID`. `internal/ipcclient/reader.go` and `internal/compose/compose.go` use it. No file in that module calls `Writer` or `Reader`. `go.mod` requires `streamproto`.

`ParseCameraID` has no caller and no test. Grep of `ParseCameraID` hits the definition only.

Cost: about 1 hour. Import edits. No wire bytes change. `frameipc`, `tcp-camera-backend`, and `ffmpeg-streamer` can then build without the `MJPG` module. `camera-web-api`, `livefeed`, the proxies, and `camera-recorder` still need `streamproto` for `Frame` and the TCP types. Do not do this in the same change as a `livefeed` package move or the sniff module.

Alias rule, reconciling the three findings: keep `type CameraID = cameraid.CameraID` in package `streamproto` so `MJPG` call sites compile. `frameipc`, `protocol`, publisher, server, stats, and `ffmpeg-streamer` must import `cameraid`, not the alias. If they keep using `streamproto.CameraID`, `GOWORK=off` still requires the proxy module. That is the kernel failure mode. The alias is for the proxy module's own callers.

Steps, commit A (build stays green, frameipc still imports streamproto):

1. Add `shared/cameraid/go.mod` module `github.com/w0rxbend/instachron/shared/cameraid`, `go 1.22.5`, no require.
2. Add `shared/cameraid/cameraid.go` with `type CameraID uint32`, `String` as `strconv.FormatUint(uint64(id), 10)`, and `ParseCameraID` as the inverse (`ParseUint` base 10, bit size 32, same error text).
3. Add `shared/cameraid/cameraid_test.go`: `String` of 0 and 17, `ParseCameraID` round trip, reject empty and a value above `math.MaxUint32`.
4. Replace the type and both funcs in `streamproto.go` with `type CameraID = cameraid.CameraID`. Keep the comment that the width is four big-endian bytes. Leave `WriteFrame` and `ReadFrame` bodies.
5. `shared/streamproto/go.mod`: `require` and `replace` `../cameraid`.
6. Add `./shared/cameraid` to `go.work`. Do not change the `go 1.22.5` line.
7. Add `COPY shared/cameraid` next to every existing `COPY shared/streamproto` in:
   - `services/camera-web-api/Dockerfile`
   - `services/tcp-camera-backend/Dockerfile`
   - `services/ffmpeg-streamer/Dockerfile`
   - `services/camera-recorder/Dockerfile` (both the `go.mod` stage and the source stage)
   - `services/camera-web-restreamer-api/Dockerfile`
   - `services/camera-web-restream-enhancer-api/Dockerfile`
   - `services/camera-web-restream-upscaler-api/Dockerfile`
   - `services/camera-web-restream-detector-api/Dockerfile`
   CI builds images with `GOWORK=off`. A new `require` without `COPY` fails the image and nothing else.

Steps, commit B (drop the proxy module from clients that do not speak MJPG):

1. `frameipc.Frame.CameraID`, `Write`, `Read`, `client.go` `Handler`, and the frameipc tests use `cameraid.CameraID`. Drop the `streamproto` import. `frameipc/go.mod` requires `cameraid` with `replace => ../cameraid` and drops `streamproto`.
2. `protocol.Header.CameraID`, `ParseDeviceHeader`, publisher, server, stats, and `server_test.go` use `cameraid.CameraID`. `DefaultCameraID` stays 0. Drop `streamproto` from `services/tcp-camera-backend/go.mod` and from its Dockerfile `COPY`.
3. `ffmpeg-streamer` config, reader, compose, and compose test use `cameraid.CameraID`. Drop `streamproto` from that `go.mod` and Dockerfile.
4. Do not edit `camera-web-api` `run.go` unless the alias fails to compile. It should keep `streamproto.CameraID` and `streamproto.Frame`.
5. `cd <module> && GOWORK=off go mod tidy` in every module whose `go.mod` changed.
6. Do not cast through a type whose `String` is not decimal. Registry keys and HTTP ids are that decimal text.

Files to add:

- `shared/cameraid/go.mod`
- `shared/cameraid/cameraid.go`
- `shared/cameraid/cameraid_test.go`

Behavior to preserve: `CameraID` stays `uint32`. `String` stays decimal. `ParseCameraID` stays the inverse and stays unused. `frameipc` header bytes 3:7, `streamproto` header bytes 16:20, and the four JPGD camera-id bytes stay big-endian. JPGS stays camera 0. `KindFrame` `0x01` and `KindOffline` `0x02` stay. `Publisher.Publish` and `PublishOffline` still emit the same Unix bytes. Do not merge the three headers. Do not thread JPGD sequence or millis through `frameipc`.

Test command:

```sh
cd shared/cameraid && GOWORK=off go test ./...
cd shared/streamproto && GOWORK=off go test ./...
cd shared/frameipc && GOWORK=off go test ./...
cd services/tcp-camera-backend && GOWORK=off go test ./...
cd services/ffmpeg-streamer && GOWORK=off go test ./...
cd services/camera-web-api && GOWORK=off go test ./...
```

Acceptance: `frameipc/go.mod` and `ffmpeg-streamer/go.mod` and `tcp-camera-backend/go.mod` do not require `streamproto`. `streamproto/go.mod` requires `cameraid`. `grep` of `streamproto` under `shared/frameipc` and `services/ffmpeg-streamer` and `services/tcp-camera-backend` is empty. Wire tests `TestRoundTrip`, `TestParseFrameHeaderWithCameraID`, and `TestReadHeader` still pass. No test has to call `ParseCameraID` except the new leaf test.

Dependencies: after checkpoint A. Not in the same change as step 3 or step 5.

### camera-id-in-mjpeg-codec

Same change as `camera-id-kernel`. Do not implement again.

Smell: Divergent Change. `type CameraID` and `String` sit in `streamproto.go` beside `Writer.WriteFrame` and `Reader.ReadFrame`.

Evidence: the quotes under `camera-id-kernel`. Lines 151, 157, and 74 of `shared/streamproto/streamproto.go`. `frameipc.go` line 66 writes bytes 3:7. `protocol.go` `HeaderSize` is 16, `CameraIDSize` is 4, `DefaultCameraID` is 0. `ParseCameraID` has no caller.

Cost: already counted on `camera-id-kernel`. A second move would churn the alias.

Steps: none of their own. Commit A and commit B on `camera-id-kernel` are this extract. Leave the alias in `streamproto`. Point `frameipc` and `protocol.Header` at `cameraid`. Do not add `protocol/camera_id.go` as a third `uint32` type. Do not cast in `publisher.Publish` beyond `cameraid.CameraID` to `frameipc`'s field of that same type. A cast that changes `String()` changes HTTP ids.

Files to add: the three `shared/cameraid` files, once.

Behavior to preserve: decimal `String`. `MJPG` bytes 16:20. `frameipc` bytes 3:7. JPGD four-byte id. JPGS 0. `WriteFrame` and `ReadFrame`.

Test command: the six commands on `camera-id-kernel`.

### cameraid-in-streamproto

Same change as `camera-id-kernel`. Do not implement again.

Smell: Divergent Change. The proxy package is the identity type for camera clients.

Evidence: `streamproto.go` line 151 `type CameraID uint32`, next to `WriteFrame`'s `PutUint32(hdr[16:20], ...)`. `frameipc.go` line 55 and `client.go` line 26 use `streamproto.CameraID`. `frameipc/go.mod` requires `streamproto`. `protocol.go` line 23 is the same type, with both magics. `tcp-camera-backend` uses only `CameraID`, not `Frame`, `Writer`, or the TCP server. `streamproto` does not import `frameipc`. `ParseCameraID` has no callers or tests.

Cost: already counted. About 1 hour if it were a separate edit. It is not.

Steps: commit B of `camera-id-kernel`. Keep the alias so existing `MJPG` call sites compile. Retarget `frameipc.Frame` and the tcp-camera-backend parser, publisher, and server. One step there, not a new step here.

Files to add: none beyond `shared/cameraid`.

Behavior to preserve: `uint32`, decimal `String`, `ParseCameraID` inverse, the three big-endian layouts, both magics, both frameipc kinds.

Test command: the six commands on `camera-id-kernel`. `shared/streamproto/streamproto_test.go`, `shared/frameipc/frameipc_test.go`, `shared/frameipc/client_test.go`, `services/tcp-camera-backend/internal/protocol/protocol_test.go`.

### imageutil-imaging-sniff

Smell: Divergent Change. `LooksLikeJPEG` is a four-byte SOI/EOI check. It lives in the module that requires `github.com/disintegration/imaging` for Lanczos and JPEG encode. Callers that only sniff then require `imaging` and `golang.org/x/image`.

Evidence. `shared/imageutil/jpeg.go` lines 16–18, 30–37, 48–54, and 62–69:

```go
const (
	markerSOI0, markerSOI1 = 0xFF, 0xD8
	markerEOI0, markerEOI1 = 0xFF, 0xD9
)

func LooksLikeJPEG(payload []byte) bool {
	if len(payload) < 4 {
		return false
	}
	return payload[0] == markerSOI0 &&
		payload[1] == markerSOI1 &&
		payload[len(payload)-2] == markerEOI0 &&
		payload[len(payload)-1] == markerEOI1
}
```

`EncodeJPEG` calls `imaging.Encode` and returns a copy (`jpeg.go` lines 50–54). `CapResolution` calls `imaging.Resize` with `imaging.Lanczos` (line 69). `shared/imageutil/go.mod` requires `imaging v1.6.2` and indirectly `golang.org/x/image v0.0.0-20191009234506-e7c1f5e7dbb8`.

`protocol.LooksLikeJPEG` (`protocol.go` lines 103–104) returns `imageutil.LooksLikeJPEG(payload)`. `services/camera-recorder/internal/recorder/camera.go` line 139 calls `imageutil.LooksLikeJPEG(f.Payload)` and no other `imageutil` function. Both `go.mod` files then require `imaging` (`camera-recorder/go.mod` lines 8–9, `tcp-camera-backend/go.mod` lines 12 and 14).

`shared/imageutil/jpeg_test.go` `TestLooksLikeJPEG` (lines 10–31) is the marker table. `TestEncodeJPEGProducesAJPEG` (line 43) checks `LooksLikeJPEG(out)`. `TestEncodeJPEGResultSurvivesBufferReuse` must stay. Do not rewrite `EncodeJPEG` onto `image/jpeg` in this change.

Cost: about 45 minutes. `imageutil` still needs `imaging` for Lanczos and encode. The sniff callers do not.

Steps, one commit. A wrapper that re-exports the sniff would keep `imageutil` on the sniff path. Do not add it.

1. Add `shared/jpegsniff` module `github.com/w0rxbend/instachron/shared/jpegsniff`, `go 1.22.5`, no require.
2. Move `LooksLikeJPEG` and the four marker constants there. Same body. Same false result for `len < 4`.
3. Move `TestLooksLikeJPEG` to `shared/jpegsniff/jpegsniff_test.go`. In `jpeg_test.go`, import `jpegsniff` for the encode test's marker check only.
4. Delete `LooksLikeJPEG` from `imageutil`. `EncodeJPEG` and `CapResolution` stay.
5. `protocol.LooksLikeJPEG` calls `jpegsniff.LooksLikeJPEG`. `camera.go` calls `jpegsniff.LooksLikeJPEG`.
6. Drop `imageutil` from `services/tcp-camera-backend/go.mod` and `services/camera-recorder/go.mod`. `go mod tidy` drops `imaging` and `x/image` from those two. Replace `COPY shared/imageutil` with `COPY shared/jpegsniff` in `services/tcp-camera-backend/Dockerfile` and `services/camera-recorder/Dockerfile` only. Leave enhancer, detector, and upscaler Dockerfiles alone. They still build `imageutil` or copy it unused. Cleaning that is not this task.
7. Add `./shared/jpegsniff` to `go.work`. Do not bump the Go line. `imageutil/go.mod` does not require `jpegsniff`.

Files to add:

- `shared/jpegsniff/go.mod`
- `shared/jpegsniff/jpegsniff.go`
- `shared/jpegsniff/jpegsniff_test.go`

Behavior to preserve: SOI `FF D8` and EOI `FF D9`. Short payloads fail. A truncated frame whose tail is still EOI still passes. That is the current comment and the current test. `EncodeJPEG` still returns a copy, not the pooled buffer. JPGD and JPGS layouts stay. `protocol.LooksLikeJPEG` stays as the name callers in the backend use.

Test command:

```sh
cd shared/jpegsniff && GOWORK=off go test ./...
cd shared/imageutil && GOWORK=off go test ./...
cd services/tcp-camera-backend && GOWORK=off go test ./...
cd services/camera-recorder && GOWORK=off go test ./...
```

Acceptance: `tcp-camera-backend/go.mod` and `camera-recorder/go.mod` do not require `imageutil` or `imaging`. `imageutil/go.mod` still requires `imaging`. `EncodeJPEG` tests pass. No edit to `imaging.Encode`.

Dependencies: after the CameraID task, because both edit `go.work` and the tcp-camera-backend Dockerfile.

### local-publish-protocol

Smell: Divergent Change. `Local` both publishes a segment (name, temp, rename, sidecar, `latest.mp4`) and lists, opens, prunes, and walks usage.

Evidence. `services/camera-recorder/internal/storage/local.go`:

- Lines 17–19: `type Local struct { root string }`.
- Lines 44–80: `BeginSegment` formats `fileName` with `20060102T150405Z` and `UnixNano` (line 55), temp `camera-%s-%s.tmp` (line 56), final path under `cameraDir` (line 57), `RelativePath` with `filepath.ToSlash` (line 71), writer is `localSegmentWriter` over `countingFile`.
- Lines 83–107: `CompleteSegment` renames, `writeMetadata`, replaces `latest.mp4`.
- Lines 110–122: `DiscardSegment` removes `tmpPath` only. Nil segment returns nil. Wrong writer type returns `errNotLocalSegment`.
- Lines 262–268: `writeMetadata`. Lines 320–326: `localSegmentWriter`.
- Line 317: `isSegmentFile` excludes `latest.mp4`.
- Lines 270–280: `readMetadata` sets `DownloadURL` to `/videos/{cameraID}/{fileName}`. `writeMetadata` does not.

`List`, `Open`, `Cameras`, `Prune`, `UsageBytes` stay on `Local`. `local_test.go` pins `BeginSegment`, `CompleteSegment`, `List`, and `Open`. No test asserts the file name pattern or the `.tmp` path.

Cost: a list-filter or usage-walk edit sits on the same type as the on-disk name. About 1 hour. Paths have to stay stable. Do this after the orphan fix so the remove-on-metadata-failure moves with `CompleteSegment`.

Steps:

1. Add unexported `segmentLayout` in `storage/segment.go`. Embed it in `Local`. `NewLocal` sets a back pointer to `*Local`.
2. Move `BeginSegment`, `CompleteSegment`, `DiscardSegment`, `writeMetadata`, `commitSegment`, `countingFile`, `localSegmentWriter`, and `errNotLocalSegment` onto that type. Promoted methods keep the `Store` set on `*Local` (`storage.go` lines 62–65).
3. Leave `List`, `Open`, `Cameras`, `Prune`, `UsageBytes`, `readMetadata`, `cameraDir`, `tmpDir`, `safeName`, `validFileName`, and `isSegmentFile` on `Local`. The new type calls those helpers. Do not copy them.
4. Do not move `DownloadURL` into `writeMetadata`.

Files to add:

- `services/camera-recorder/internal/storage/segment.go`

Behavior to preserve: name `{UTC 20060102T150405Z}_{UnixNano}.mp4`, temp `{root}/.tmp/camera-{safeName}-{fileName}.tmp`, final `{root}/camera-{safeName}/{fileName}`, `RelativePath` with forward slashes, sidecar `{fileName}.json`, `latest.mp4` replaced on each complete, `isSegmentFile` excludes `latest.mp4`, `safeName` and `validFileName` stay, `DownloadURL` stays out of the sidecar, metadata failure still removes `finalPath`, nil discard does not touch the store, `errNotLocalSegment` still fires for a foreign writer.

Test command:

```sh
cd services/camera-recorder && GOWORK=off go test ./internal/storage/
```

Acceptance: `*Local` still implements `Store`. `TestLocalCompleteListAndOpen` and the metadata-failure test pass without edits, or with a call through `*Local` only. No new assertion of the name pattern is required. There is still no test of the on-disk pattern. Do not invent a golden name in this change.

Dependencies: `segment-metadata-orphan`.

### camera-segment-lifecycle

Smell: Divergent Change. `Camera` owns the queue and the segment protocol. A timelapse edit and an encoder-failure edit are the same type.

Evidence. `services/camera-recorder/internal/recorder/camera.go`:

- Lines 21–42: `Camera` holds `queue chan streamproto.Frame`. `activeSegment` holds `pending`, `encoder`, `startedAt`, `lastRecorded`.
- Lines 95–105: `run` sets `finalizeCtx := context.Background()` before the loop.
- Lines 133–173: `handleFrame` calls `shouldKeep`, then `openSegment` when `st.seg == nil`.
- Lines 218–233: `openSegment` calls `store.BeginSegment`, then `newEncoder`. On encoder error it calls `store.DiscardSegment` and returns the error. It does not publish.
- Lines 238–261: `finishSegment` returns on nil. Else `encoder.Close`, `Writer.Close`, `CompleteSegment`, `Prune`. Any error before a successful complete calls `abortSegment`.
- Lines 266–272: `discardSegment` calls `encoder.Kill`, not `Close`, then `DiscardSegment`. Nil returns.
- Lines 278–281: `abortSegment` calls `DiscardSegment`.

`shouldKeep` is already a function (lines 191–203). Do not make a type for it. `shouldRotate` (lines 205–213) stays on `Camera`.

`segment_test.go` is package `recorder`. It calls unexported `openSegment`, `finishSegment`, `discardSegment`, and `shouldRotate` on `*Camera` (`TestOpenSegmentStartsAnEncoder` at line 198 and the tests below it).

Cost: about 90 minutes. The policy still has to be pinned by `segment_test.go`.

Steps:

1. Add unexported `segmentSession` in `recorder/segment.go`. Move `activeSegment`, `openSegment`, `finishSegment`, `discardSegment`, and `abortSegment` onto it.
2. Leave `Submit`, `run`, `handleFrame`, `shouldKeep`, `keepEvery`, `shouldRotate`, and the inactive ticker on `Camera`. `Camera` calls the new type. `shouldRotate` still takes `*activeSegment`. Same package, so the type can move file without a second name.
3. Update `segment_test.go` to construct the new type. Do not leave `Camera` wrappers after that. `TestShouldRotate` stays on `Camera`.
4. Do not move `shouldRotate` in this step. Do not change `run`'s `context.Background()`.

Files to add:

- `services/camera-recorder/internal/recorder/segment.go`

Behavior to preserve: order stays `BeginSegment` then `EncoderFactory`. Encoder start error calls `DiscardSegment` and does not publish. `finishSegment` order stays `Encoder.Close`, `Writer.Close`, `CompleteSegment`, then `Prune`. Any error before `CompleteSegment` calls `DiscardSegment`. `discardSegment` calls `Kill`, not `Close`. A nil segment does not touch the store. `run` still finalizes with `context.Background()`. `streamproto.Frame` stays the input. This service has no `frameipc`.

Test command:

```sh
cd services/camera-recorder && GOWORK=off go test ./internal/recorder/
```

Acceptance: the six segment tests and `TestShouldRotate` pass. `shouldKeep` is still a function. No timelapse change.

Dependencies: none on the storage extract. Do it after that extract anyway so one recorder review is not two refactors.

### camera-web-api-god-run

Smell: Long Method. `Run` owns process lifecycle and the frame bridge. A rotation or sequence change edits HTTP shutdown and the TCP listen gate.

Evidence. `services/camera-web-api/internal/app/run.go`:

```go
func Run(ctx context.Context) error {
	tcpEnabled := envconf.String("TCP_ENABLED", "true") != "false"
	// ...
	OnFrame: func(cameraID streamproto.CameraID, jpeg []byte) {
		id := cameraID.String()
		if angle := rotCfg.Get(id); !angle.IsZero() {
			jpeg = rotation.Apply(jpeg, angle)
		}
		registry.Push(id, jpeg)
		seqs[cameraID]++
		broadcaster.Publish(streamproto.Frame{
			Timestamp: time.Now(),
			Sequence:  seqs[cameraID],
			CameraID:  cameraID,
			Payload:   jpeg,
		})
	},
```

Line 38: TCP on unless `TCP_ENABLED` is the string `"false"`. Lines 71–74: `OnOffline` calls `registry.MarkOffline(cameraID.String())`. `OnDisconnect` is `registry.MarkAllOffline`. Lines 91–99: `CreateOnSubscribe: true`, `LogSubscribers: true`. Lines 104 and 109: `ReadTimeout` 10s, shutdown 5s. Lines 52–53: `seqs` is written only on the IPC reader goroutine. The increment happens before `Publish`, so the first frame for a camera is sequence 1.

The four proxy `Run` functions pass a transform to `livefeed.Serve`. This one must not. Ingress is `frameipc` plus rotation, not a TCP upstream.

`services/camera-web-api/internal/rotation/rotation_test.go` pins `Normalize` and `Apply` only. Nothing pins publish order or sequence numbers.

Cost: about 45 minutes. A pipeline fix can break process lifecycle if it stays in `Run`.

Steps:

1. Add a type in `internal/app/ingress.go` that holds the rotation config, registry, broadcaster, and `seqs map[streamproto.CameraID]uint64`.
2. Move `OnFrame`, `OnOffline`, and `OnDisconnect` onto it. `Run` builds the `ipcclient.Handler` from that type.
3. Leave env load, `TCP_ENABLED`, `NewTCPServer`, and `http.Server` in `Run`.
4. Do not call `livefeed.Serve`. Do not start the sequence at 0. The `++` stays before `Publish`.
5. Do not add a test that needs a live socket. There is no `Run` test. Do not retune `rotation_test.go`.

Files to add:

- `services/camera-web-api/internal/app/ingress.go`

Behavior to preserve: first sequence is 1. `rotation.Apply` only when `Angle` is not zero. Rotated bytes are what `registry.Push` and `broadcaster.Publish` see. `MarkOffline` and `MarkAllOffline` stay. `CreateOnSubscribe` true. `LogSubscribers` true. TCP listens only when `TCP_ENABLED` is not `"false"`. HTTP `ReadTimeout` 10s. Shutdown 5s. `CameraID` on the published frame is the IPC id, not a new counter.

Test command:

```sh
cd services/camera-web-api && GOWORK=off go test ./...
```

Acceptance: `Run` no longer contains `rotation.Apply` or `seqs[`. `ingress.go` does not import `net/http`. `go test` is green. Sequence and rotation order are still untested. Do not claim they are covered.

Dependencies: CameraID alias must already compile. No code change in this task if the alias is in place. Do not retarget this file at `cameraid` unless commit B of the kernel task left it importing `streamproto` only for `Frame`.

### detector-session-wiring

Smell: Divergent Change. `Detector` owns the ORT session and the stream policy (`Process`, `lastDets`, `detectEveryN`, `logStats`).

Do this only after `detector-session-owner` is merged. Do not also create a `Session` type. That move puts `Process` and the tensors on opposite types from this one, and doing both undoes the split.

Evidence. `detector.go`:

- Lines 58–77: `session`, `inputTensor`, `outputTensor`, `mu`, `lastDets`, `frameCount` on one struct.
- Lines 84–102: `ortOnce` / `ortInitErr`. First `cfg.OrtLibPath` only.
- Lines 113–133: `newTensors` shape `[1, 3, H, W]`. Output is transposed or channel-first.
- Lines 167–200: `New` calls `initORT`, `probeModel`, `newTensors`. If `NewAdvancedSession` fails, both tensors are destroyed.
- Lines 288–291: `Destroy` order is session, input tensor, output tensor.
- Lines 296–299: `Detect` holds `mu` and calls `infer`.
- Line 302: `const detectEveryN = 15`.
- Lines 307–339: `Process` runs `inferenceOnly` when `n%detectEveryN == 0` and `TryLock` works, stores `lastDets`, always calls `annotateJPEG`, pushes the original JPEG on annotate error, then `logStats`.
- Lines 358–372: `inferenceOnly` fills `inputTensor.GetData`, `session.Run`, reads `outputTensor.GetData`, only under `mu`.
- Lines 415–434: `annotateJPEG` calls `Annotate` and `imaging.Encode`.
- Lines 438–444: `infer` is `inferenceOnly` then `annotateJPEG`.

Package tests do not cover `Process`, `Detect`, `Destroy`, or `annotateJPEG`.

Cost: about 1 hour. Frame-skip and push-on-error edits stop sharing a type with `Destroy` order. A bad move that drops `TryLock` around `inputTensor.GetData` and `session.Run` races the reused ORT buffers.

Steps:

1. Confirm `run.go` already defers `Destroy` until `Serve` returns. If the goroutine is back, stop and redo `detector-session-owner`. Do not split on top of the race.
2. Add a type in `process.go`. Move `Process`, `logStats`, `lastDets`, `lastDetsMu`, `frameIn`, `frameDet`, `lastLog`, and `frameCount` onto it. It holds `*Detector` and calls the existing locked `inferenceOnly` and `annotateJPEG`.
3. Keep `Detector.Process` as a one-line delegate so `run.go` can still assign `*Detector` to `frameProcessor`. `frameProcessor` is `Process(jpeg []byte, push func([]byte))` (`run.go` lines 23–25).
4. Do not move `session`, `inputTensor`, `outputTensor`, `mu`, `initORT`, `newTensors`, `probeModel`, `Destroy`, `Detect`, `infer`, or `session.Run`.
5. Do not move `annotateJPEG` or `toNRGBA` in this change. A later change can move those two to `annotate.go` as package functions that still call `Annotate`. Not now.
6. Do not edit `preprocess.go`, `postprocess.go`, or `draw.go`.
7. Do not add an ONNX characterization test. `New` needs `libonnxruntime.so`, which CI does not provide. Moving the functions without editing their bodies is the safety net. Say that in the change description.

Files to add:

- `services/camera-web-restream-detector-api/internal/detect/process.go`

Behavior to preserve: `initORT` once per process, first `OrtLibPath` only. Input shape `[1, 3, H, W]`. Transposed versus channel-first output stays. `New` still destroys both tensors if `AdvancedSession` fails. `Destroy` order stays. `inferenceOnly` still touches tensor data and `session.Run` only under `mu`. `Process` still infers every 15th frame when `TryLock` works, annotates `lastDets` on every frame, and pushes the original JPEG if annotate fails. `Detect` still holds `mu` and returns `infer`'s detections plus the annotated JPEG. `letterbox`, `toTensor`, `parseOutput`, `nms`, and `Annotate` stay.

Test command:

```sh
cd services/camera-web-restream-detector-api && GOWORK=off go test ./...
```

Acceptance: `Detector` no longer has `lastDets` or `frameCount`. `Detector.Process` still exists and delegates. `go test` is green. `Process` is still not executed by tests. Do not claim inference was verified.

Dependencies: `detector-session-owner`.

### shell-vs-live-grid

Smell: divergent change. `app.vue` is the shell and the live grid. Column count, row height, and the LIVE GRID toolbar change the same SFC as the top bar and the focus pane.

Evidence. `dashboard/app.vue`:

- Lines 29–43: `gridCols` is compact 4, comfy 2, default 3. `gridRowMinHeight` is compact `180px`, comfy `280px`, default `220px`.
- Lines 56–74: `AppTopBar`, `AppSettings`, `AppSidePanel`.
- Lines 81–121: subbar title `LIVE GRID`, density buttons write `settings.density`, HUD button writes `settings.overlays`, `CameraTile` gets `cam`, `focusedId === cam.id`, `settings.overlays`, `settings.accent`, and emits `focus` and `snapshot`.
- Lines 45–49: accent watcher stays on the shell.
- Lines 21–27: `handleFocus` and `handleSnapshot` stay on the shell. `handleSnapshot` calls `window.open(snapshotUrl(cam.id), '_blank')`.

No dashboard tests. `dashboard/package.json` has `nuxt` and `vue` only. Scripts are `build`, `dev`, `generate`, `preview`, `postinstall`. No `test` script.

Cost: about 40 minutes. A grid change should not edit the shell.

Steps:

1. Add `dashboard/components/CameraGrid.vue`.
2. Move the subbar, `gridCols`, `gridRowMinHeight`, and the `CameraTile` `v-for` into it.
3. Props: `cameras`, `density`, `overlays`, `accent`, `focusedId`. Emits: density, overlays, `focus`, `snapshot`. Do not mutate a prop. The parent still owns `settings`.
4. Leave `DashboardSettings`, `focusedId`, `handleSnapshot`, `handleFocus`, the accent watcher, `AppTopBar`, `AppSettings`, `AppSidePanel`, `AppFocusPane`, and `AppEventLog` on `app.vue`.
5. Keep the scoped or page CSS that the grid uses. Move those rules with the markup. Do not drop a class.

Files to add:

- `dashboard/components/CameraGrid.vue`

Behavior to preserve: compact 4 / `180px`, comfy 2 / `280px`, default 3 / `220px`. `CameraTile` still receives `cam`, `focused`, `overlays`, and `accent`, and still emits `focus` and `snapshot`. Subbar buttons still set density to comfy, regular, or compact, and still toggle overlays. Labels stay `1×2`, `2×3`, `3×4`, and `HUD`.

Test command: no Go module. No npm test. If dependencies are installed:

```sh
cd dashboard && npm run build
```

Acceptance: `app.vue` no longer contains `gridCols` or `LIVE GRID`. The image URL is still decided inside `CameraTile`, not here.

Dependencies: none. Do not combine with the HUD extract.

### tile-feed-vs-hud

Smell: divergent change. `CameraTile.vue` is the browser MJPEG image and a fake HUD clock.

Evidence. `dashboard/components/CameraTile.vue`:

- Line 52: `:src="streamUrl(cam.id)"` on `v-if="cam.online"`.
- Lines 20–25: `watch` on `cam.online` starts `setInterval(() => pulse.value++, 1000)`.
- Lines 28–36: `fps` uses `pulse.value % 3`. `ts` uses `Date.now()` and `offlineMin`.
- Lines 57–60: `NO SIGNAL` and `LAST FRAME · {{ cam.offlineMin }}m AGO`.
- Lines 71–102: HUD shows `LIVE` or `OFFLINE`, `TS`, `String(fps).padStart(2, '0')`, `BR`.
- Line 69: `CameraReticle`. Line 87: `CameraSignalBars`. The `img` does not read `pulse`, `fps`, or `ts`.

Cost: about 40 minutes. A stream-image change and a fake FPS change edit the same component.

Steps:

1. Add `dashboard/components/CameraTileHud.vue`.
2. Move `pulse`, the interval, `fps`, `ts`, and the HUD markup (`hud-tl`, `hud-tr`, `hud-bottom`) into it. Move the `.hud*` style rules with the markup. `onUnmounted` must still clear the interval.
3. Leave on `CameraTile`: the `img`, the `NO SIGNAL` placeholder, the scanlines div, the crosshair, the footer, and the snap button.
4. The HUD root must stay `position: static` so absolute HUD nodes still position against `.feed-area`. Do not add a wrapper with `position: relative`.
5. Do not bind the `img` to `pulse`.

Files to add:

- `dashboard/components/CameraTileHud.vue`

Behavior to preserve: while `cam.online`, the `img` src stays `streamUrl(cam.id)`. Offline copy stays `NO SIGNAL`, with `LAST FRAME` when `offlineMin` is set. `pulse` still increments every 1000ms. `fps` and `ts` formulas stay. HUD still shows `LIVE` or `OFFLINE`, `TS`, padded FPS, and `BR`. Scanlines still depend on `cam.online && overlays`, not on `settings.scanlines`.

Test command: no Go test. Same `cd dashboard && npm run build` if dependencies are installed. There is no component test.

Acceptance: `CameraTile.vue` script no longer has `setInterval` or `pulse`. The template still has `streamUrl(cam.id)`. Scoped HUD CSS moved with the markup.

Dependencies: `shell-vs-live-grid`, so the two Vue diffs are not one change. The tile does not need the grid extract to compile. The order is for review size.

## Appendix: refuted findings

Do not turn these into tasks. The code matches the quotes. The defect claimed is not a split.

### camera-id-three-wires

`CameraID` is one shared `uint32` identity, not three change reasons. `protocol` and `frameipc` use the exported type and do not read `streamproto` internals. `Publisher.Publish` (`publisher.go` lines 126–131) and `camera-web-api` `OnFrame` copy the same value with no mapping. A `uint32` alias split would not change JPGD, JPGS, `frameipc`, `streamproto`, or multipart bytes. The intimacy defect is not real. The real defect is the module edge, and that is `camera-id-kernel`. Do not add `protocol.CameraID` and `frameipc.CameraID` as two more types. Do not cast in `Publish` beyond the leaf type.

### serve-mixes-http-tcp-cameras

`Serve` and `ServiceConfig` exist. The wiring in `shared/livefeed/service.go` lines 52–98 matches the dossier. The file has one reason to change: the shared restream-proxy process. Browser routes already live in `httpapi.go`. TCP reconnect lives in `streamproto.TCPUpstream`. `camera-web-api` never calls `Serve`. Moving the function to `shared/restream` would not separate two change reasons and would not change JPGD, JPGS, `frameipc`, `streamproto`, or multipart bytes. Do not add `shared/restream/go.mod`. Do not delete `shared/livefeed/service.go`.

### segment-path-root

The quotes match `local.go` (`validFileName` lines 309–310, `safeName` lines 291–306, `BeginSegment` line 55, `Open` lines 202–209, `Prune` lines 139–145, symlink lines 105–106). The escape is not reachable from those functions. `validFileName` rejects `/` and `\`. `safeName` rewrites `.` and separators, so `cameraDir` cannot leave `root`. `BeginSegment` sets `FileName` to `UTC_nano.mp4`. `Open` follows a symlink only after `readMetadata`, and the only symlink written is `latest.mp4`, which has no sidecar JSON. `Prune` uses that same generated `FileName`. Splitting `path.go` would not change JPGD, JPGS, `frameipc`, `streamproto`, or multipart bytes. Do not add `os.Root` in this pass.

## Appendix: unverified highs

Do not implement. `UNVERIFIED_HIGH_IDS` is empty. No high finding was left unverified. If a later pass cannot re-open the file, it is not a task.

## Backlog

Not tasks. Do not start these while a confirmed change is open. Do not promote one because it sits near a file you are editing.

Later package moves, after the CameraID leaf, and not in that change:

- `livefeed-two-languages` (med). Move `Broadcaster` and `Serve` into package `proxyfeed` under the same `livefeed` module. Leave `Hub`, `Registry`, `Info`, and `NewCameraAPI` with no `streamproto` import. `proxyfeed` may import `livefeed`. `livefeed` must not import `proxyfeed`. No new process and no new `go.mod`. This is not the refuted `shared/restream` move. `Serve` has no test. A bad move can break the `upstreamDone` join.
- `pool-queue-vs-upscale` (med). Move the image body of `process`, plus `upscale` and `stepsFor`, into `services/camera-web-restream-upscaler-api/internal/pipeline/upscale.go`. Leave the queue, drop-oldest `Process`, and `Close` on `Pool`. Do not split `stepsFor` further. `TestStepsFor` must stay green.
- `camera-id-leaf` (med). Same move as `camera-id-kernel`. Do not file it again.

In-place guards. No new package. Not this pass:

- `frameipc-payload-cap` (med). `frameipc.Read` allocates `make([]byte, payloadSize)` with no ceiling (`frameipc.go` lines 92–96). `Write` narrows `len(m.Payload)` to `uint32` (`frameipc.go` line 67). Reject an over-long payload in `Write` before `PutUint32`. Reject `payloadSize` above that same frameipc-local ceiling in `Read` before `make`. Zero payload stays legal for `KindOffline`. Do not share the constant with `streamproto`. A ceiling below the backend max (`MAX_FRAME_BYTES` default 5 MiB) would reject live IPC frames. The publisher already caps JPEG before `Write`.
- `stream-id-hub-leak` (med). `hubForStream` with `CreateOnSubscribe` keeps every new id (`httpapi.go`). Proxies pass the zero `APIOptions` and do not take this path. Guard after `Unsubscribe`: drop the hub if this call created it, `LatestFrame` is still nil, and it has no subscribers.
- `offline-without-refcount` (med). `handleConnection` (`server.go` lines 157–162) publishes `KindOffline` for ids seen on that conn only. Two conns on one id can mark the camera offline while the newer conn is up. A server-wide refcount is the fix. `TestHandleConnection` does not cover two conns.
- `ort-model-path` (med). `initORT` and `New` pass `OrtLibPath` and `ModelPath` through with no path check (`detector.go` lines 95–102 and 188–195). Guard in `detector.go` before any ONNX path API. Do not split `detect` from config again.
- `ffmpeg-output-argv` (med). `ffmpegArgs` appends `cfg.streamURL` as an argument (`ffmpeg.go`). Allow only `rtmp` and `rtmps`. Reject empty and a value that starts with `-`. `ffmpegPath` stays one path. No shell. Do not split `ffmpegArgs` again.
- `http-camera-id` (med). `handleSnapshot` and `handleStream` use the raw path id. Call `ParseCameraID` there and in recorder `handleVideoFile` and `parseListFilter`. Reject a value that does not parse. Do not create a hub for a rejected id. Do this only after `ParseCameraID` lives in `cameraid`.
- `host-http-bind` (med). Compose publishes HTTP ports on all host interfaces. Publish browser HTTP on `127.0.0.1` by default. Leave camera TCP `5000` reachable. Do not change in-container `HTTP_ADDR`. Plan `0.0.0.0` for protocol listen stays.
- `ipc-socket-remove` (med). `Publisher.Listen` does `os.Remove(p.socketPath)` then `net.Listen("unix", ...)`. Require the path under the ipc directory, remove only an existing socket, `chmod 0660` after listen. Clients keep the same socket path.

Unmeasured performance. No number. No `Benchmark` function in the repo. Do not rewrite image math on a guess:

- `annotate-pixel-box` (med). `toNRGBA` uses `At`/`Set` (`detector.go` lines 447–458). Bench first with `b.Loop`, `-benchmem`, `-count=10`, a baseline YCbCr JPEG. Then one algorithm change. `benchstat`. Do not delete `Annotate`'s `Pix` copy in that step. Do not claim `DrawYCbCr` runs for an `*image.NRGBA` destination.
- `infer-double-decode` (med). `Process` decodes in `inferenceOnly` and again in `annotateJPEG` (`detector.go` lines 301–332 and 415–420). After the annotate bench, one `imaging.Decode` in `Process`. Do not change `letterbox`, `toTensor`, or `TryLock` in that step.
- `enhancer-frame-alloc` (med). `avgLuminance32` resizes the full frame (`enhance.go`). Bench `ProcessCamera` first. If the profile lands there, sample luminance without `imaging.Resize`. Do not cache `gift.New` in that same step.
- `hub-drop-newest` (low). `Hub.Push` drops the new frame (`hub.go` lines 68–80). Switching to `dropchan.Send` changes policy. Confirm with a full-buffer test before calling it a latency win. No number yet. Do not merge `Hub` with `Broadcaster`.

Dashboard, low, not a task:

- `focus-pane-histogram`. Move `bars`, `barColor`, and the histogram markup from `AppFocusPane.vue` into `AppFocusPaneHistogram.vue`. Leave endpoints and `openSnapshot`. The histogram is not camera data.

Left alone on purpose, still not tasks: no empty-grid state, `useCameras` always sets `online: true`, `settings.scanlines` is unread, two density controls, hardcoded event log, `latencyMs ?? 42`.

## Skill notes

- `rust-linux-apps` does not apply. No Rust, no `Cargo.toml`, no `.rs`. Do not port the dashboard or the services.
- `architecture-review` does not apply. `ontoly` is not on `PATH`. This review is from the code.
- `frontend-dev-guidelines` is for MUI and TanStack. This UI is Nuxt Vue. Do not use that layout.
- Go skills that do not match this repo stay unused: `grpc`, `graphql`, `cobra`, `viper`, `database`, `wire`, `fx`, `dig`, `samber`. None of those libraries are in these modules.
- `strategic-ddd` supplied the context map. `architecture-patterns` supplied package placement inside existing processes. `grasp` keeps each codec the expert of its own header. Architecture was used only to refuse a new deployable service.
- `gof-patterns`: do not replace `Serve`'s transform func with a Strategy interface. Do not merge `Hub` and `Broadcaster` into one Observer. Do not add State for a nil segment. `FrameSource` stays a one-method interface so `TCPServer` does not import `livefeed`.

## Risks

- `Destroy` during an in-flight `inferenceOnly` if the `ctx.Done` goroutine stays. Step 1 is the fix. A later split that puts `session.Run` outside `mu` brings the race back.
- A CameraID move that forgets a `replace`, or a Dockerfile `COPY`, fails that module under `GOWORK=off` or fails the image build. Local `go test` without `GOWORK=off` hides it.
- A `uint32` cast that changes `String()` changes HTTP ids and registry keys. `String` must stay base-10 `FormatUint`.
- `segment_test.go` calls unexported `Camera` methods. The recorder extract must update those tests in the same change. No test asserts the on-disk name pattern.
- `Serve`, `TCPServer`, `TCPUpstream`, `Broadcaster`, and `Detector.Process` have no tests. A green `go test` does not execute them.
- The hub leak grows only if clients open many distinct `/cameras/{id}/stream` URLs on `camera-web-api` (`CreateOnSubscribe` true). Proxies do not.
- Accept backoff gives up after 64 failures and returns. Callers still log that error and keep the process up. The port is then stuck again. Matching the device server is the whole task. Do not also change process lifetime.
- A frameipc ceiling below 5 MiB would reject live frames. That guard is backlog, and the publisher already caps JPEG on today's backend path.
- Dashboard: a move can drop scoped CSS or the `img` src. The `img` must keep `streamUrl(cam.id)`.
- `readMetadata` still writes `DownloadURL` from the handler route. Do not put that string in the sidecar while moving files.

## What this review did not run

- No `go test`, no `go test -race`, no `go vet`, no `errcheck`, no `gofmt -l`.
- No Docker build. No `npm run build`.
- No benchmark, no pprof, no load test. No speedup number.
- No `govulncheck`. No CVE lookup. `pkg.go.dev` was not queried.
- No `ontoly`. No git history to prove co-change.
- Modules outside the files named in the confirmed findings were not re-reviewed for new smells.
- `IMPROVEMENTS_PLAN.md` was read, not edited. Phase 6 proxy metric names are still absent. `camera-recorder` has its own counters.
- HTTP multipart was not re-tested. `ReadFrame` still ignores flags and `headerLen`.
- Dashboard accessibility, `scanlines` wiring, and the two density controls were not changed.

Next: edit `services/camera-web-restream-detector-api/internal/app/run.go` as step 1. Run `cd services/camera-web-restream-detector-api && GOWORK=off go test ./...`. Stop.
