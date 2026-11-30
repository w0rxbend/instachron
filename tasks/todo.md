# Tasks

Order inside a behavior-moving task: characterization test, then the extract, then that same test. A task that only copies bytes into an image has no new test. Re-run the module tests it must not change.

Verification for a Go task is `cd <module> && go test ./...` and the same command with `GOWORK=off`. A checkpoint is `just test` from the repo root. Do not run `go test ./...` from the repo root.

Each task leaves the modules it touches green. Prefer staying inside the module. A new module is only `shared/cameraid` and `shared/jpegsniff`.

## Task 1: Move CameraID out of the MJPG codec

**Description:** One move for `camera-id-kernel`, `camera-id-in-mjpeg-codec`, and `cameraid-in-streamproto`. `CameraID`, `String`, and `ParseCameraID` leave `shared/streamproto`. The MJPG codec keeps an alias so current callers still compile. No caller is retargeted here. That is Tasks 4–8. No Docker edit here. That is Tasks 2–3.

`TestRoundTrip` and `TestMultipleFramesRoundTrip` already pin header bytes 16:20. Nothing pins `String` or `ParseCameraID`.

1. Add those cases to `shared/streamproto/streamproto_test.go`: `String(0)` is `0`, `String(17)` is `17`, `ParseCameraID` round-trips both, `""` fails, a value above `math.MaxUint32` fails, and the error text stays `invalid camera id %q`. Run `cd shared/streamproto && GOWORK=off go test ./...`.
2. Move the type and both functions to `shared/cameraid`. Leave `type CameraID = cameraid.CameraID` in `streamproto`, plus the comment that the width is four big-endian bytes. Move the new tests to `shared/cameraid/cameraid_test.go` and remove them from `streamproto_test.go`. `WriteFrame` and `ReadFrame` stay. `ParseCameraID` stays unused.
3. Run the leaf tests and the streamproto tests again, with and without `GOWORK=off`.

Module `github.com/w0rxbend/instachron/shared/cameraid`, `go 1.22.5`, no require. `streamproto/go.mod` requires it with `replace => ../cameraid`. Add `./shared/cameraid` to `go.work`. Do not change the `go 1.22.5` line. Tidy may create `shared/streamproto/go.sum`. That file is the require, not a second design.

**Acceptance criteria:**

- [ ] `cameraid.CameraID` is a `uint32`. `String` is `strconv.FormatUint(uint64(id), 10)`. `ParseCameraID` is the old inverse, including the error text.
- [ ] `streamproto.CameraID` is an alias of `cameraid.CameraID`. Wire tests pass with no assertion edits. Bytes 16:20 stay big-endian.
- [ ] `go.work` lists `./shared/cameraid` and is still `go 1.22.5`.
- [ ] `ParseCameraID` has no production caller. HTTP handlers do not start calling it.

**Verification:**

- [ ] Tests pass: `cd shared/cameraid && go test ./...`
- [ ] Tests pass: `cd shared/streamproto && go test ./...`
- [ ] CI match: `cd shared/cameraid && GOWORK=off go test ./...`
- [ ] CI match: `cd shared/streamproto && GOWORK=off go test ./...`
- [ ] Build succeeds: `cd shared/streamproto && GOWORK=off go mod tidy` does not change `go.mod` after the require is in place
- [ ] Manual check: `rg "func \(id CameraID\) String|func ParseCameraID" shared/streamproto` is empty. The alias line is the only `CameraID` declaration there.

**Dependencies:** None

**Files likely touched:**

- `go.work`
- `shared/cameraid/go.mod`
- `shared/cameraid/cameraid.go`
- `shared/cameraid/cameraid_test.go`
- `shared/streamproto/streamproto.go`
- `shared/streamproto/go.mod`
- `shared/streamproto/go.sum` if tidy creates it
- `shared/streamproto/streamproto_test.go` only while the characterization is written, then the new cases leave with the move

**Estimated scope:** M (6 files plus `go.sum`. Cap is 5. The sixth is `go.work`. Workspace `go test` ignores the `replace` without it. Do not split that line off.)

## Task 2: Copy shared/cameraid into five images

**Description:** Image half of Task 1. Not a second split. CI builds with `GOWORK=off`. A `replace => ../cameraid` fails the image if the directory was not copied. Add `COPY shared/cameraid` beside every existing `COPY shared/streamproto` in the file, including a `go.mod` stage and a source stage when both exist. No Go edit.

**Acceptance criteria:**

- [ ] Each listed Dockerfile copies `shared/cameraid` once per stage that already copies `shared/streamproto`.
- [ ] No Go file changes. `streamproto` COPY lines stay.

**Verification:**

- [ ] Tests pass: `cd services/camera-web-api && go test ./...`
- [ ] Tests pass: `cd services/camera-recorder && go test ./...`
- [ ] Tests pass: `cd services/camera-web-restreamer-api && go test ./...`
- [ ] Tests pass: `cd services/camera-web-restream-enhancer-api && go test ./...`
- [ ] Tests pass: `cd services/camera-web-restream-upscaler-api && go test ./...`
- [ ] Build succeeds: same five with `GOWORK=off`
- [ ] Manual check: `rg "shared/cameraid" ` on those five Dockerfiles shows a match next to each `streamproto` COPY

**Dependencies:** Task 1

**Files likely touched:**

- `services/camera-web-api/Dockerfile`
- `services/camera-recorder/Dockerfile`
- `services/camera-web-restreamer-api/Dockerfile`
- `services/camera-web-restream-enhancer-api/Dockerfile`
- `services/camera-web-restream-upscaler-api/Dockerfile`

**Estimated scope:** M (5 files)

## Task 3: Copy shared/cameraid into the other three images

**Description:** Same rule as Task 2 for the images that did not fit. The device and ffmpeg Dockerfiles still copy `streamproto` until Tasks 6 and 8. This task only adds `cameraid`.

**Acceptance criteria:**

- [ ] Each listed Dockerfile copies `shared/cameraid` beside each `shared/streamproto` COPY.
- [ ] No Go file changes.

**Verification:**

- [ ] Tests pass: `cd services/camera-web-restream-detector-api && go test ./...`
- [ ] Tests pass: `cd services/tcp-camera-backend && go test ./...`
- [ ] Tests pass: `cd services/ffmpeg-streamer && go test ./...`
- [ ] Build succeeds: same three with `GOWORK=off`
- [ ] Manual check: `rg "shared/cameraid"` on those three Dockerfiles matches

**Dependencies:** Task 1

**Files likely touched:**

- `services/camera-web-restream-detector-api/Dockerfile`
- `services/tcp-camera-backend/Dockerfile`
- `services/ffmpeg-streamer/Dockerfile`

**Estimated scope:** M (3 files)

## Checkpoint: After Tasks 1–3

- [ ] `just test` from the repo root
- [ ] `cd shared/cameraid && GOWORK=off go test ./...`
- [ ] `cd shared/streamproto && GOWORK=off go test ./...`
- [ ] `GOWORK=off go mod tidy` in `shared/cameraid` and `shared/streamproto` does not change `go.mod`
- [ ] `gofmt -l` is empty on touched Go files
- [ ] Every Dockerfile that copies `streamproto` also copies `cameraid`
- [ ] Image build only if Docker is available. A missing COPY fails the image and nothing else.

## Task 4: Point frameipc at cameraid

**Description:** `frameipc.Frame.CameraID`, `Write`, `Read`, and `client.go` `Handler` stop importing `streamproto`. `frameipc_test.go` uses an untyped constant and does not need an edit. `TestRoundTrip` and `TestClientUnknownMessageTypeIsSkipped` already pin the 11-byte header.

1. Run `cd shared/frameipc && go test ./...` before the edit.
2. Switch the field and the callbacks to `cameraid.CameraID`. Drop the `streamproto` import. `go.mod` requires `cameraid` with `replace => ../cameraid` and drops `streamproto`.
3. Run the same tests again, with and without `GOWORK=off`.

Magic `0xAA` `0xBB`, `KindFrame` `0x01`, `KindOffline` `0x02`, and camera id at bytes 3:7 stay. Do not add a payload ceiling. That is backlog.

**Acceptance criteria:**

- [ ] `rg streamproto shared/frameipc` is empty.
- [ ] `go.mod` requires `cameraid` and does not require `streamproto`.
- [ ] Round-trip and unknown-kind tests pass with no byte changes.

**Verification:**

- [ ] Tests pass: `cd shared/frameipc && go test ./...`
- [ ] CI match: `cd shared/frameipc && GOWORK=off go test ./...`
- [ ] Build succeeds: `GOWORK=off go mod tidy` in `shared/frameipc` does not change `go.mod`
- [ ] Manual check: header layout in `Write` and `Read` is still 11 bytes

**Dependencies:** Task 1

**Files likely touched:**

- `shared/frameipc/frameipc.go`
- `shared/frameipc/client.go`
- `shared/frameipc/client_test.go`
- `shared/frameipc/go.mod`

**Estimated scope:** M (4 files, plus `go.sum` if tidy rewrites it)

## Task 5: Point device-backend production code at cameraid

**Description:** `protocol.Header`, `ParseDeviceHeader`, publisher, server, and stats use `cameraid.CameraID`. `server_test.go` still says `streamproto.CameraID`. That still implements the interface, because the alias is the same type. The module still requires `streamproto` until Task 6.

`TestParseFrameHeaderWithCameraID` and `TestReadHeader` already pin JPGD and JPGS. Run them first, then switch the four production files, then run them again.

Add a `cameraid` require and `replace => ../../shared/cameraid`. Do not drop `streamproto` in this task. `DefaultCameraID` stays 0. Do not add `protocol/camera_id.go`.

**Acceptance criteria:**

- [ ] The four production files do not import `streamproto`.
- [ ] JPGD magic `0x4A504744`, JPGS magic `0x4A504753`, `HeaderSize` 16, and `DefaultCameraID` 0 stay.
- [ ] `server_test.go` still compiles against the alias. Module tests pass.

**Verification:**

- [ ] Tests pass: `cd services/tcp-camera-backend && go test ./...`
- [ ] CI match: `cd services/tcp-camera-backend && GOWORK=off go test ./...`
- [ ] Build succeeds: tidy does not drop `streamproto` yet, because `server_test.go` still imports it
- [ ] Manual check: `rg streamproto services/tcp-camera-backend --glob '!**/server_test.go' --glob '!**/go.*' --glob '!**/Dockerfile'` is empty

**Dependencies:** Task 1

**Files likely touched:**

- `services/tcp-camera-backend/internal/protocol/protocol.go`
- `services/tcp-camera-backend/internal/publisher/publisher.go`
- `services/tcp-camera-backend/internal/server/server.go`
- `services/tcp-camera-backend/internal/server/stats.go`
- `services/tcp-camera-backend/go.mod`

**Estimated scope:** M (5 files)

## Task 6: Drop streamproto from the device backend

**Description:** Finish Task 5. `server_test.go` imports `cameraid`. Tidy drops the `streamproto` require. The Dockerfile drops `COPY shared/streamproto` and keeps the `cameraid` COPY from Task 3. `Publisher.Publish` and `PublishOffline` still emit the same Unix bytes.

1. Run `TestHandleConnection` first.
2. Rename the test's `streamproto.CameraID` uses to `cameraid.CameraID`.
3. Run the same test, then tidy.

**Acceptance criteria:**

- [ ] `rg streamproto services/tcp-camera-backend` is empty, Dockerfile included.
- [ ] `go.mod` requires `cameraid` and does not require `streamproto`.
- [ ] `TestHandleConnection` passes. Offline behavior is unchanged.

**Verification:**

- [ ] Tests pass: `cd services/tcp-camera-backend && go test ./...`
- [ ] CI match: `cd services/tcp-camera-backend && GOWORK=off go test ./...`
- [ ] Build succeeds: `GOWORK=off go mod tidy` does not change `go.mod`
- [ ] Manual check: Dockerfile still copies `frameipc` and `cameraid`

**Dependencies:** Tasks 3 and 5

**Files likely touched:**

- `services/tcp-camera-backend/internal/server/server_test.go`
- `services/tcp-camera-backend/go.mod`
- `services/tcp-camera-backend/Dockerfile`

**Estimated scope:** M (3 files)

## Checkpoint: After Tasks 4–6

- [ ] `just test`
- [ ] `cd shared/frameipc && go test ./...` and `GOWORK=off go test ./...`
- [ ] `cd services/tcp-camera-backend && go test ./...` and `GOWORK=off go test ./...`
- [ ] Tidy does not change those `go.mod` files
- [ ] `gofmt -l` is empty on touched Go files
- [ ] `rg streamproto shared/frameipc services/tcp-camera-backend` is empty

## Task 7: Point ffmpeg-streamer at cameraid

**Description:** This service stores a camera id and never writes an MJPG frame. `config_test.go` already pins `--camera-id 42` without importing `streamproto`. Run it first. Switch `config.go`, `reader.go`, `compose.go`, and `compose_test.go` to `cameraid.CameraID`. `go.mod` requires `cameraid` (`replace => ../../shared/cameraid`) and drops `streamproto`. Do not edit the Dockerfile here.

**Acceptance criteria:**

- [ ] No Go file under `services/ffmpeg-streamer` imports `streamproto`.
- [ ] `go.mod` does not require `streamproto`. It requires `cameraid`.
- [ ] `TestLoadConfigParsesCameraIDFlag` still expects camera id 42. No MJPG writer is added.

**Verification:**

- [ ] Tests pass: `cd services/ffmpeg-streamer && go test ./...`
- [ ] CI match: `cd services/ffmpeg-streamer && GOWORK=off go test ./...`
- [ ] Build succeeds: tidy does not change `go.mod`
- [ ] Manual check: `rg streamproto services/ffmpeg-streamer --glob '!Dockerfile'` is empty

**Dependencies:** Task 1

**Files likely touched:**

- `services/ffmpeg-streamer/internal/app/config.go`
- `services/ffmpeg-streamer/internal/ipcclient/reader.go`
- `services/ffmpeg-streamer/internal/compose/compose.go`
- `services/ffmpeg-streamer/internal/compose/compose_test.go`
- `services/ffmpeg-streamer/go.mod`

**Estimated scope:** M (5 files)

## Task 8: Drop the streamproto image copy from ffmpeg-streamer

**Description:** Close Task 7 for the review's grep. Remove `COPY shared/streamproto` from the Dockerfile. Keep `frameipc` and the `cameraid` COPY from Task 3. No Go edit.

**Acceptance criteria:**

- [ ] `rg streamproto services/ffmpeg-streamer` is empty.
- [ ] The Dockerfile still copies `shared/frameipc` and `shared/cameraid`.

**Verification:**

- [ ] Tests pass: `cd services/ffmpeg-streamer && go test ./...`
- [ ] CI match: `cd services/ffmpeg-streamer && GOWORK=off go test ./...`
- [ ] Build succeeds: Go tests still pass. The Dockerfile has no `streamproto` line.
- [ ] Manual check: `rg streamproto services/ffmpeg-streamer` prints nothing

**Dependencies:** Tasks 3 and 7

**Files likely touched:**

- `services/ffmpeg-streamer/Dockerfile`

**Estimated scope:** S (1 file)

## Task 9: Land shared/jpegsniff with LooksLikeJPEG

**Description:** Start of `imageutil-imaging-sniff`. Do not switch callers yet. Do not delete the `imageutil` function yet. A wrapper in `imageutil` is forbidden, so this task only adds the leaf. The delete is Task 12, after Tasks 10 and 11.

`shared/imageutil/jpeg_test.go` `TestLooksLikeJPEG` already pins SOI `FF D8`, EOI `FF D9`, and `len < 4`.

1. Run `cd shared/imageutil && go test ./...`.
2. Copy `LooksLikeJPEG` and the four marker constants to `shared/jpegsniff`, same body. Copy `TestLooksLikeJPEG` to `jpegsniff_test.go`. Leave `imageutil` as it is.
3. Run both modules. Add `./shared/jpegsniff` to `go.work`. Do not bump `go 1.22.5`.

Module `github.com/w0rxbend/instachron/shared/jpegsniff`, no require.

**Acceptance criteria:**

- [ ] `jpegsniff.LooksLikeJPEG` matches today's result, including short payloads and a short body whose tail is still EOI.
- [ ] `imageutil.LooksLikeJPEG` still exists. Callers are unchanged.
- [ ] `go.work` lists the new module and is still `go 1.22.5`.

**Verification:**

- [ ] Tests pass: `cd shared/jpegsniff && go test ./...`
- [ ] Tests pass: `cd shared/imageutil && go test ./...`
- [ ] CI match: both with `GOWORK=off`
- [ ] Build succeeds: `jpegsniff/go.mod` has no `require`
- [ ] Manual check: marker constants are `0xFF, 0xD8` and `0xFF, 0xD9`

**Dependencies:** Tasks 1 and 6. Both this task and Task 1 edit `go.work`. Task 6 settles the device Dockerfile first.

**Files likely touched:**

- `go.work`
- `shared/jpegsniff/go.mod`
- `shared/jpegsniff/jpegsniff.go`
- `shared/jpegsniff/jpegsniff_test.go`

**Estimated scope:** M (4 files)

## Checkpoint: After Tasks 7–9

- [ ] `just test`
- [ ] `cd services/ffmpeg-streamer && GOWORK=off go test ./...`
- [ ] `cd shared/jpegsniff && GOWORK=off go test ./...`
- [ ] `rg streamproto services/ffmpeg-streamer services/tcp-camera-backend shared/frameipc` is empty
- [ ] Tidy and `gofmt -l` clean on touched Go files
- [ ] Sniff callers still use `imageutil`. That is expected until Tasks 10–12.

## Task 10: Point the device JPEG check at jpegsniff

**Description:** `protocol.LooksLikeJPEG` is the name the backend already calls. `TestLooksLikeJPEG` in `protocol_test.go` pins it. Run that test, then make the body call `jpegsniff.LooksLikeJPEG`. Drop `imageutil` from this module. `replace => ../../shared/jpegsniff`. In the Dockerfile, replace the `imageutil` COPY with `jpegsniff`. Keep `frameipc` and `cameraid`.

**Acceptance criteria:**

- [ ] `protocol.LooksLikeJPEG` still exists and delegates to `jpegsniff`.
- [ ] `go.mod` does not require `imageutil`, `imaging`, or `golang.org/x/image`.
- [ ] JPGD and JPGS tests still pass. The marker test still passes.

**Verification:**

- [ ] Tests pass: `cd services/tcp-camera-backend && go test ./...`
- [ ] CI match: `cd services/tcp-camera-backend && GOWORK=off go test ./...`
- [ ] Build succeeds: tidy does not put `imageutil` back
- [ ] Manual check: Dockerfile copies `jpegsniff` and does not copy `imageutil`

**Dependencies:** Tasks 6 and 9

**Files likely touched:**

- `services/tcp-camera-backend/internal/protocol/protocol.go`
- `services/tcp-camera-backend/go.mod`
- `services/tcp-camera-backend/Dockerfile`

**Estimated scope:** M (3 files)

## Task 11: Point the recorder JPEG check at jpegsniff

**Description:** `camera.go` calls `imageutil.LooksLikeJPEG` and nothing else in that module. `camera_test.go` `TestLooksLikeJPEG` pins the same markers. Run it, then switch both files to `jpegsniff`. Drop `imageutil` from `go.mod`. `replace => ../../shared/jpegsniff`. Replace the `imageutil` COPY with `jpegsniff` in both Docker stages. Do not move segment methods in this task.

**Acceptance criteria:**

- [ ] `camera.go` and `camera_test.go` do not import `imageutil`.
- [ ] `go.mod` does not require `imageutil`, `imaging`, or `golang.org/x/image`.
- [ ] `TestLooksLikeJPEG` and `TestShouldKeepAppliesTimelapseInterval` pass.

**Verification:**

- [ ] Tests pass: `cd services/camera-recorder && go test ./...`
- [ ] CI match: `cd services/camera-recorder && GOWORK=off go test ./...`
- [ ] Build succeeds: tidy does not put `imageutil` back
- [ ] Manual check: Dockerfile copies `jpegsniff`, not `imageutil`

**Dependencies:** Task 9

**Files likely touched:**

- `services/camera-recorder/internal/recorder/camera.go`
- `services/camera-recorder/internal/recorder/camera_test.go`
- `services/camera-recorder/go.mod`
- `services/camera-recorder/Dockerfile`

**Estimated scope:** M (4 files)

## Task 12: Delete LooksLikeJPEG from imageutil

**Description:** Callers no longer need the function. Delete `LooksLikeJPEG` and the marker constants from `shared/imageutil/jpeg.go`. Delete `TestLooksLikeJPEG` from `jpeg_test.go`. The same test now lives in `jpegsniff` from Task 9. Run it again.

`TestEncodeJPEGProducesAJPEG` calls `LooksLikeJPEG` today. Check SOI and EOI inline in that test. Do not import `jpegsniff` from `imageutil`. The review's step 7 says `imageutil/go.mod` does not require `jpegsniff`. `EncodeJPEG` still returns a copy. Do not rewrite it onto `image/jpeg`. `TestEncodeJPEGResultSurvivesBufferReuse` stays.

**Acceptance criteria:**

- [ ] `rg LooksLikeJPEG shared/imageutil` is empty.
- [ ] `imageutil/go.mod` still requires `imaging` and does not require `jpegsniff`.
- [ ] Encode tests pass. `jpegsniff` `TestLooksLikeJPEG` passes.

**Verification:**

- [ ] Tests pass: `cd shared/imageutil && go test ./...`
- [ ] Tests pass: `cd shared/jpegsniff && go test ./...`
- [ ] CI match: both with `GOWORK=off`
- [ ] Build succeeds: tidy does not add `jpegsniff` to `imageutil`
- [ ] Manual check: `EncodeJPEG` still copies out of the buffer

**Dependencies:** Tasks 10 and 11

**Files likely touched:**

- `shared/imageutil/jpeg.go`
- `shared/imageutil/jpeg_test.go`

**Estimated scope:** S (2 files)

## Checkpoint: After Tasks 10–12

- [ ] `just test`
- [ ] `cd shared/jpegsniff && go test ./...` and `GOWORK=off go test ./...`
- [ ] `cd shared/imageutil && go test ./...` and `GOWORK=off go test ./...`
- [ ] `cd services/tcp-camera-backend && go test ./...` and `GOWORK=off go test ./...`
- [ ] `cd services/camera-recorder && go test ./...` and `GOWORK=off go test ./...`
- [ ] Tidy and `gofmt -l` clean
- [ ] `tcp-camera-backend/go.mod` and `camera-recorder/go.mod` do not require `imageutil` or `imaging`

## Task 13: Move segment publish off Local

**Description:** `local-publish-protocol`. `TestLocalCompleteListAndOpen` pins the happy path only. It does not pin the name, the temp path, the sidecar, or `latest.mp4`. Do not add `commitSegment`. The metadata-failure orphan is not this task. Move the current body unchanged.

1. Extend `local_test.go` before the move. After a successful `CompleteSegment`, assert the file name matches `^[0-9]{8}T[0-9]{6}Z_[0-9]+\.mp4$`, the temp path is gone, the mp4 is `{root}/camera-{safeName}/{fileName}`, the sidecar is `{fileName}.json` and its JSON has no `DownloadURL`, `latest.mp4` is a symlink to that file name, and `List` does not return `latest.mp4`. Run `cd services/camera-recorder && go test ./internal/storage/`.
2. Add unexported `segmentLayout` in `storage/segment.go`. Embed it in `Local`. `NewLocal` sets a back pointer to `*Local`. Move `BeginSegment`, `CompleteSegment`, `DiscardSegment`, `writeMetadata`, `countingFile`, `localSegmentWriter`, and `errNotLocalSegment` onto it. Promoted methods keep `Store` on `*Local`.
3. Leave `List`, `Open`, `Cameras`, `Prune`, `UsageBytes`, `readMetadata`, `cameraDir`, `tmpDir`, `safeName`, `validFileName`, and `isSegmentFile` on `Local`. The new type calls those helpers. Do not copy them. Run the same storage tests, then the module.

**Acceptance criteria:**

- [ ] The new layout assertions pass before the move and after it, with no assertion edits in between.
- [ ] `*Local` still implements `Store`. Happy-path `TestLocalCompleteListAndOpen` passes.
- [ ] `DownloadURL` is still set only in `readMetadata`, never in the sidecar.
- [ ] No `commitSegment` and no `os.Root`. Name, temp, and `latest.mp4` rules are unchanged.

**Verification:**

- [ ] Tests pass: `cd services/camera-recorder && go test ./...`
- [ ] CI match: `cd services/camera-recorder && GOWORK=off go test ./...`
- [ ] Build succeeds: package storage tests pass, then the module
- [ ] Manual check: `List`, `Open`, `Cameras`, `Prune`, and `UsageBytes` are still declared on `Local`

**Dependencies:** Task 11. Different file. The dependency keeps the recorder diff in one review wave.

**Files likely touched:**

- `services/camera-recorder/internal/storage/local_test.go`
- `services/camera-recorder/internal/storage/local.go`
- `services/camera-recorder/internal/storage/segment.go`

**Estimated scope:** M (3 files)

## Task 14: Move segment lifecycle off Camera

**Description:** `camera-segment-lifecycle`. `segment_test.go` already pins open, finish, discard, and `shouldRotate`. No new characterization. `shouldKeep` stays a function. `shouldRotate` stays on `Camera`.

1. Run `cd services/camera-recorder && go test ./internal/recorder/`.
2. Add unexported `segmentSession` in `recorder/segment.go`. Move `activeSegment`, `openSegment`, `finishSegment`, `discardSegment`, and `abortSegment` onto it. `Camera` calls it. `shouldRotate` still takes `*activeSegment`.
3. Point the segment tests at the new type. Do not leave `Camera` wrappers. `TestShouldRotate` stays on `Camera`. Run the same tests. Do not change `run`'s `context.Background()`.

**Acceptance criteria:**

- [ ] Encoder start error calls `DiscardSegment` and does not publish. Order stays `BeginSegment`, then `EncoderFactory`.
- [ ] `finishSegment` order stays `Encoder.Close`, `Writer.Close`, `CompleteSegment`, then `Prune`. Any error before `CompleteSegment` calls `DiscardSegment`.
- [ ] `discardSegment` calls `Kill`, not `Close`. A nil segment does not touch the store.
- [ ] `shouldKeep` is still a function. `shouldRotate` is still on `Camera`. The six segment tests and `TestShouldRotate` pass.

**Verification:**

- [ ] Tests pass: `cd services/camera-recorder && go test ./...`
- [ ] CI match: `cd services/camera-recorder && GOWORK=off go test ./...`
- [ ] Build succeeds: `./internal/recorder/` passes, then the module
- [ ] Manual check: `Submit`, `run`, `handleFrame`, `keepEvery`, and the inactive ticker are still on `Camera`

**Dependencies:** Tasks 11 and 13

**Files likely touched:**

- `services/camera-recorder/internal/recorder/segment.go`
- `services/camera-recorder/internal/recorder/camera.go`
- `services/camera-recorder/internal/recorder/segment_test.go`

**Estimated scope:** M (3 files)

## Task 15: Move detector stream policy off the session

**Description:** `detector-session-wiring` only. Not `detector-session-owner`, and not a `Session` type. Those fight this split.

Stop if `internal/app/run.go` still starts a goroutine whose body is `det.Destroy`. Do not split on top of that race. The defer fix is not this task.

No characterization test. `New` needs `libonnxruntime.so`, which CI does not provide. `preprocess_test.go`, `postprocess_test.go`, and `classfilter_test.go` do not load a model. Do not add an ONNX test. Do not retune those three files. Moving the functions without editing their bodies is the safety net. Say that in the change description. Run the existing detect tests before and after.

Add a type in `process.go`. Move `Process`, `logStats`, `lastDets`, `lastDetsMu`, `frameIn`, `frameDet`, `lastLog`, and `frameCount` onto it. It holds `*Detector` and calls the existing locked `inferenceOnly` and `annotateJPEG`. `Detector.Process` stays a one-line delegate so `run.go` can still use `*Detector` as the frame processor.

Do not move `session`, `inputTensor`, `outputTensor`, `mu`, `initORT`, `newTensors`, `probeModel`, `Destroy`, `Detect`, `infer`, `inferenceOnly`, `annotateJPEG`, `toNRGBA`, or `session.Run`. Do not add `session.go` or `annotate.go`. Do not edit `preprocess.go`, `postprocess.go`, or `draw.go`.

**Acceptance criteria:**

- [ ] `Detector` no longer has `lastDets` or `frameCount`. `Detector.Process` still exists and delegates.
- [ ] `detectEveryN` stays 15. `TryLock` still wraps `inferenceOnly`. Annotate failure still pushes the original JPEG.
- [ ] `Destroy` order stays session, input tensor, output tensor. `initORT` stays `sync.Once`.
- [ ] Existing detect tests pass. `Process` is still not executed. Do not claim inference was verified.

**Verification:**

- [ ] Tests pass: `cd services/camera-web-restream-detector-api && go test ./...`
- [ ] CI match: `cd services/camera-web-restream-detector-api && GOWORK=off go test ./...`
- [ ] Build succeeds: the module tests compile without an ONNX library
- [ ] Manual check: `run.go` was not edited. `rg "func \(d \*Detector\) Process" ` still finds the delegate.

**Dependencies:** None in this plan. Blocked in the tree if the `ctx.Done` `Destroy` goroutine is still present. See Open Questions in `tasks/plan.md`.

**Files likely touched:**

- `services/camera-web-restream-detector-api/internal/detect/process.go`
- `services/camera-web-restream-detector-api/internal/detect/detector.go`

**Estimated scope:** S (2 files)

## Checkpoint: After Tasks 13–15

- [ ] `just test`
- [ ] `cd services/camera-recorder && go test ./...` and `GOWORK=off go test ./...`
- [ ] `cd services/camera-web-restream-detector-api && go test ./...` and `GOWORK=off go test ./...`
- [ ] `gofmt -l` empty on touched Go files
- [ ] Recorder on-disk names are unchanged. Detector numeric files are unchanged.

## Task 16: Move the camera-web-api IPC bridge out of Run

**Description:** `camera-web-api-god-run`. Nothing pins publish order or sequence numbers. `rotation_test.go` pins `Normalize` and `Apply` only. Do not retune it. Do not open a socket. Do not call `livefeed.Serve`.

1. Add `ingress_test.go` first, socket-free. First `OnFrame` for a camera publishes sequence 1. The second publishes sequence 2. A zero angle does not replace the payload bytes. The published `CameraID` is the IPC id. `MarkOffline` and `MarkAllOffline` run from `OnOffline` and `OnDisconnect`. The test may construct `livefeed` registry and broadcaster in process. It must not listen.
2. Add the type in `internal/app/ingress.go`. It holds the rotation config, registry, broadcaster, and `seqs map[streamproto.CameraID]uint64`. Move `OnFrame`, `OnOffline`, and `OnDisconnect` onto it. The increment stays before `Publish`. `rotation.Apply` runs only when `Angle` is not zero. Rotated bytes are what `Push` and `Publish` see.
3. `Run` builds the `ipcclient.Handler` from that type. Leave env load, `TCP_ENABLED`, `NewTCPServer`, and `http.Server` in `Run`. Run the new test and `cd services/camera-web-api && go test ./...`.

Keep `streamproto.CameraID` and `streamproto.Frame`. Do not retarget this file at the `cameraid` package. `CreateOnSubscribe` stays true. `LogSubscribers` stays true. TCP listens only when `TCP_ENABLED` is not the string `"false"`. HTTP `ReadTimeout` stays 10s. Shutdown stays 5s.

**Acceptance criteria:**

- [ ] The new test was failing or not compiling before the type existed, and it passes after the extract.
- [ ] `Run` contains neither `rotation.Apply` nor `seqs[`.
- [ ] `ingress.go` does not import `net/http`. `Run` does not call `livefeed.Serve`.
- [ ] API options and the TCP gate stay in `Run` with the same values.

**Verification:**

- [ ] Tests pass: `cd services/camera-web-api && go test ./...`
- [ ] CI match: `cd services/camera-web-api && GOWORK=off go test ./...`
- [ ] Build succeeds: rotation package tests still pass
- [ ] Manual check: `rg "livefeed.Serve" services/camera-web-api` is empty

**Dependencies:** Task 1. The alias must already compile. No import edit is required in this task.

**Files likely touched:**

- `services/camera-web-api/internal/app/ingress_test.go`
- `services/camera-web-api/internal/app/ingress.go`
- `services/camera-web-api/internal/app/run.go`

**Estimated scope:** M (3 files)

## Task 17: Move the live grid out of app.vue

**Description:** `shell-vs-live-grid`. No dashboard test runner. Do not add one. The characterization is the current template: compact is 4 columns and `180px`, comfy is 2 and `280px`, default is 3 and `220px`. `CameraTile` receives `cam`, `focused`, `overlays`, and `accent`, and emits `focus` and `snapshot`.

1. Read those bindings in `app.vue` and keep them.
2. Add `dashboard/components/CameraGrid.vue`. Move the subbar, `gridCols`, `gridRowMinHeight`, and the `CameraTile` `v-for`. Move the scoped or page CSS those nodes use. Do not drop a class.
3. Props: `cameras`, `density`, `overlays`, `accent`, `focusedId`. Emits: density, overlays, `focus`, `snapshot`. Do not mutate a prop. The parent still owns `settings`.

Leave `DashboardSettings`, `focusedId`, `handleSnapshot`, `handleFocus`, the accent watcher, `AppTopBar`, `AppSettings`, `AppSidePanel`, `AppFocusPane`, and `AppEventLog` on `app.vue`. Labels stay `1×2`, `2×3`, `3×4`, and `HUD`. The image URL stays inside `CameraTile`.

**Acceptance criteria:**

- [ ] `app.vue` no longer contains `gridCols` or `LIVE GRID`.
- [ ] Column counts and row heights match the three density values above.
- [ ] `CameraTile` props and emits are unchanged. `handleSnapshot` still calls `window.open` on the shell.

**Verification:**

- [ ] Tests pass: no Go module and no `npm test`
- [ ] Build succeeds: `cd dashboard && npm run build` if `node_modules` is already present. Do not install it for this task.
- [ ] Manual check: shell still renders `AppTopBar`, `AppSettings`, `AppSidePanel`, `AppFocusPane`, and `AppEventLog`

**Dependencies:** Task 16. The order keeps a UI diff out of the Go diffs. The Vue file does not need Task 16 to compile.

**Files likely touched:**

- `dashboard/components/CameraGrid.vue`
- `dashboard/app.vue`

**Estimated scope:** S (2 files)

## Task 18: Move the tile HUD out of CameraTile

**Description:** `tile-feed-vs-hud`. No component test. Do not add one. Do not do the focus-pane histogram.

While `cam.online`, the image `src` is `streamUrl(cam.id)`. Offline copy is `NO SIGNAL`, and `LAST FRAME` when `offlineMin` is set. `pulse` increments every 1000ms. `fps` uses `pulse % 3`. `ts` uses `Date.now()` and `offlineMin`. HUD shows `LIVE` or `OFFLINE`, `TS`, padded FPS, and `BR`.

1. Confirm those bindings in `CameraTile.vue`.
2. Add `CameraTileHud.vue`. Move `pulse`, the interval, `fps`, `ts`, and the HUD markup (`hud-tl`, `hud-tr`, `hud-bottom`). Move the `.hud*` rules. `onUnmounted` still clears the interval.
3. Leave the `img`, the `NO SIGNAL` placeholder, the scanlines div, the crosshair, the footer, and the snap button on `CameraTile`. The HUD root stays `position: static`. Do not add a wrapper with `position: relative`. Do not bind the `img` to `pulse`. Scanlines stay `cam.online && overlays`, not `settings.scanlines`.

**Acceptance criteria:**

- [ ] `CameraTile.vue` script has no `setInterval` and no `pulse`.
- [ ] The template still has `streamUrl(cam.id)` on the online image.
- [ ] HUD text and the 1000ms tick stay. The interval is cleared on unmount.
- [ ] Scoped HUD CSS moved with the markup. No `position: relative` wrapper.

**Verification:**

- [ ] Tests pass: no dashboard test script
- [ ] Build succeeds: `cd dashboard && npm run build` if `node_modules` is already present
- [ ] Manual check: offline copy and scanlines condition are still on `CameraTile`

**Dependencies:** Task 17. The tile does not need the grid to compile. The order keeps the two Vue diffs apart.

**Files likely touched:**

- `dashboard/components/CameraTileHud.vue`
- `dashboard/components/CameraTile.vue`

**Estimated scope:** S (2 files)

## Checkpoint: After Tasks 16–18

- [ ] `just test`
- [ ] `cd services/camera-web-api && go test ./...` and `GOWORK=off go test ./...`
- [ ] `cd dashboard && npm run build` if `node_modules` is already present
- [ ] No `npm test`
- [ ] `app.vue` has no `gridCols`. `CameraTile.vue` has no `setInterval`. The image still uses `streamUrl(cam.id)`.
- [ ] Human reviewed the plan before any of these tasks were implemented
