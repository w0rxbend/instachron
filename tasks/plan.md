# Implementation Plan: Confirmed structural splits

## Overview

Eight confirmed structural splits. No new process. No second wire format. Two leaf modules (`shared/cameraid`, `shared/jpegsniff`), then in-module extracts for the recorder, the detector, `camera-web-api`, and the dashboard.

The CameraID move and the JPEG-sniff move are one responsibility each. They are sliced so a task stays at or under 5 files and leaves that module's tests green. Task 1 is the one exception: 6 files. `go.work` is the sixth. Workspace `go test` ignores a `go.mod` replace, so that line cannot wait.

Do not stop after Task 1. Docker COPY tasks close that move before the first checkpoint. Do not start a second design for the same move.

Source: `.review/deep-review.md`. `IMPROVEMENTS_PLAN.md` is not part of this work.

## Architecture Decisions

- Stay a modular monolith. Processes in `docker-compose.yml` and modules in `go.work` stay the topology.
- `streamproto` does not import `frameipc`. Do not merge JPGD, JPGS, the 11-byte IPC header, the 32-byte MJPG header, or HTTP multipart.
- `streamproto.CameraID` becomes `type CameraID = cameraid.CameraID`. MJPG callers keep compiling. `frameipc`, the device backend, and `ffmpeg-streamer` import `cameraid` and drop the `streamproto` require. Do not add a third `uint32` type.
- `LooksLikeJPEG` moves to `shared/jpegsniff` with no require. No re-export left in `imageutil`. `EncodeJPEG` and `CapResolution` stay.
- Recorder, detector, ingress, and dashboard extracts stay inside the current module. No new `go.mod` for those.
- A package that leaves its module updates that module's `go.mod` (`require` plus `replace`) and the Dockerfiles that copy the old tree. CI sets `GOWORK=off`. `just test` does not.
- New modules are `go 1.22.5`. Do not bump `go.work`. Do not move `draw.go` into a 1.22.5 module. The detector module stays `go 1.25.0`.
- One responsibility move per task. `camera-id-in-mjpeg-codec` and `cameraid-in-streamproto` are Task 1, not extra tasks.
- Do not create `shared/restream`, `shared/livefeed/proxyfeed`, `detect/session.go`, or `detect/annotate.go`.
- Do not call `livefeed.Serve` from `camera-web-api`. Do not call `ParseCameraID` from HTTP.
- In-place confirmed fixes are not tasks. See Open Questions.

## Dependency graph

```text
Task 1 CameraID leaf + streamproto alias
  ├── Tasks 2–3  Docker COPY shared/cameraid
  ├── Task 4     frameipc drops streamproto
  ├── Tasks 5–6  device backend drops streamproto
  ├── Tasks 7–8  ffmpeg-streamer drops streamproto
  └── Task 16    ingress extract (alias already compiles)

Task 9 jpegsniff leaf (after Tasks 1 and 6; both edit go.work or the device Dockerfile)
  ├── Task 10    device LooksLikeJPEG
  ├── Task 11    recorder LooksLikeJPEG
  └── Task 12    delete imageutil.LooksLikeJPEG (after 10 and 11)

Task 13 Local publish extract (after Task 11 only so camera.go is quiet; different file)
Task 14 Camera segment extract (after Tasks 11 and 13)
Task 15 Detector stream policy (no shared files; do not start on the Destroy race)
Task 17 CameraGrid (after the Go tasks)
Task 18 CameraTileHud (after Task 17)
```

Safe to parallelize after Checkpoint D, and only then: Tasks 13, 15, and 16 are different modules. Not safe: Task 1 with Tasks 2–9, Task 11 with Task 14, Task 15 with any edit of `detector.go` or `run.go`.

## Task List

### Phase 1: CameraID kernel

- [ ] Task 1: Move CameraID out of the MJPG codec
- [ ] Task 2: Copy shared/cameraid into five images
- [ ] Task 3: Copy shared/cameraid into the other three images

### Checkpoint: CameraID leaf is wired

- [ ] `just test` from the repo root
- [ ] `cd shared/cameraid && GOWORK=off go test ./...`
- [ ] `cd shared/streamproto && GOWORK=off go test ./...`
- [ ] `GOWORK=off go mod tidy` in those two modules does not change `go.mod`
- [ ] `gofmt -l` is empty on touched Go files

### Phase 2: Drop the proxy module from non-MJPG clients

- [ ] Task 4: Point frameipc at cameraid
- [ ] Task 5: Point device-backend production code at cameraid
- [ ] Task 6: Drop streamproto from the device backend

### Checkpoint: IPC and device backend

- [ ] `just test`
- [ ] `cd shared/frameipc && go test ./...` and `GOWORK=off go test ./...`
- [ ] `cd services/tcp-camera-backend && go test ./...` and `GOWORK=off go test ./...`
- [ ] Tidy does not change those `go.mod` files
- [ ] `gofmt -l` is empty on touched Go files

### Phase 3: ffmpeg-streamer and the sniff leaf

- [ ] Task 7: Point ffmpeg-streamer at cameraid
- [ ] Task 8: Drop the streamproto image copy from ffmpeg-streamer
- [ ] Task 9: Land shared/jpegsniff with LooksLikeJPEG

### Checkpoint: CameraID clients done, sniff not switched yet

- [ ] `just test`
- [ ] `cd services/ffmpeg-streamer && GOWORK=off go test ./...`
- [ ] `cd shared/jpegsniff && GOWORK=off go test ./...`
- [ ] `grep -R streamproto services/ffmpeg-streamer services/tcp-camera-backend shared/frameipc` is empty
- [ ] Tidy and `gofmt -l` clean on touched Go files

### Phase 4: Sniff callers

- [ ] Task 10: Point the device JPEG check at jpegsniff
- [ ] Task 11: Point the recorder JPEG check at jpegsniff
- [ ] Task 12: Delete LooksLikeJPEG from imageutil

### Checkpoint: Sniff leaf is the only marker check

- [ ] `just test`
- [ ] `cd shared/jpegsniff && go test ./...`
- [ ] `cd shared/imageutil && go test ./...`
- [ ] `cd services/tcp-camera-backend && go test ./...`
- [ ] `cd services/camera-recorder && go test ./...`
- [ ] Repeat each with `GOWORK=off`
- [ ] Tidy and `gofmt -l` clean

### Phase 5: Recorder and detector

- [ ] Task 13: Move segment publish off Local
- [ ] Task 14: Move segment lifecycle off Camera
- [ ] Task 15: Move detector stream policy off the session

### Checkpoint: Recorder and detector

- [ ] `just test`
- [ ] `cd services/camera-recorder && go test ./...` and `GOWORK=off go test ./...`
- [ ] `cd services/camera-web-restream-detector-api && go test ./...` and `GOWORK=off go test ./...`
- [ ] `gofmt -l` empty on touched Go files

### Phase 6: Other services, then dashboard

- [ ] Task 16: Move the camera-web-api IPC bridge out of Run
- [ ] Task 17: Move the live grid out of app.vue
- [ ] Task 18: Move the tile HUD out of CameraTile

### Checkpoint: Complete

- [ ] `just test`
- [ ] `cd services/camera-web-api && go test ./...` and `GOWORK=off go test ./...`
- [ ] `cd dashboard && npm run build` if `node_modules` is already present
- [ ] No `npm test`. The dashboard has no test script
- [ ] Human reviewed this plan before implementation

Full acceptance criteria, files, and per-task commands are in `tasks/todo.md`.

## Risks and Mitigations

| Risk | Impact | Mitigation |
| --- | --- | --- |
| Task 1 is 6 files | Med | The sixth is `go.work`. Do not drop it. Every later task stays at or under 5. |
| Image build without `COPY shared/cameraid` | High | Tasks 2 and 3 run before Checkpoint A. Host `go test` will not catch a missing COPY. |
| Workspace `go test` hides a missing `replace` | High | Every Go task also runs `GOWORK=off go test ./...`. Checkpoint runs `just test` too. |
| A `String()` that is not base-10 changes HTTP ids | High | Characterization covers `0` and `17`. Wire tests stay on the old bytes. |
| `segment_test.go` calls unexported `Camera` methods | Med | Task 14 updates those tests in the same change. No wrapper left. |
| Destroy races `inferenceOnly` if the `ctx.Done` goroutine stays | High | Task 15 stops if that goroutine is present. The fix is not a task here. |
| Local extract moves the metadata-failure orphan | Med | Task 13 does not add `commitSegment`. It moves the current body. |
| No test runs `Detector.Process`, `Serve`, or `Run` | Med | Do not claim they passed. Green means the existing package tests passed. |
| Dashboard move drops scoped CSS or `streamUrl(cam.id)` | Med | Tasks 17 and 18 say which nodes stay. No dashboard test runner. |
| `go.sum` appears when a module gains its first require | Low | Tidy it in that task. Do not hand-edit versions. |

## Open Questions

- Unverified highs: none. `UNVERIFIED_HIGH_IDS` is empty. Do not invent one.
- Refuted `camera-id-three-wires`. One `uint32` identity, not three types. `protocol` and `frameipc` do not read `streamproto` internals. Do not add `protocol.CameraID` and `frameipc.CameraID`. Do not cast in `Publish` beyond the leaf type.
- Refuted `serve-mixes-http-tcp-cameras`. `Serve` is one restream-proxy composition root. Do not add `shared/restream`. Do not delete `shared/livefeed/service.go`.
- Refuted `segment-path-root`. `validFileName` and `safeName` already keep paths under root. The quoted escape is not reachable. Do not add `path.go` or `os.Root`.
- Confirmed, not a structural split, not a task: `detector-session-owner`. Delete the `ctx.Done` goroutine that calls `det.Destroy`. `defer det.Destroy()` so it runs after `livefeed.Serve` returns. The review tells the next editor to do this first. This plan does not schedule it. Task 15 must stop if that goroutine is still there.
- Confirmed, not a structural split, not a task: `segment-metadata-orphan`. On `writeMetadata` failure, remove `finalPath` before returning. `errcheck` will reject a bare `_ = os.Remove` there. This plan does not schedule it. Task 13 must not mix that fix into the extract.
- Confirmed, not a structural split, not a task: `tcp-accept-stops-fanout`. `acceptWithBackoff` in `tcpserver.go`, same numbers as the device server, no shared constant, no new file. Do not combine it with Task 1.
- The review order is shutdown, orphan, accept backoff, then CameraID. This plan's order is the kernel first, because the assignment is structural splits only. Accept that reorder before implementation, or do the three in-place fixes outside this task list first.
- Med and low backlog stays backlog. Do not promote: `livefeed-two-languages`, `pool-queue-vs-upscale`, `camera-id-leaf` (same move as Task 1), `frameipc-payload-cap`, `stream-id-hub-leak`, `offline-without-refcount`, `ort-model-path`, `ffmpeg-output-argv`, `http-camera-id`, `host-http-bind`, `ipc-socket-remove`, `annotate-pixel-box`, `infer-double-decode`, `enhancer-frame-alloc`, `hub-drop-newest`, `focus-pane-histogram`.
- The review ran no tests, no Docker build, no `npm run build`, no race detector, and no benchmark. A green task here does not create that evidence.
