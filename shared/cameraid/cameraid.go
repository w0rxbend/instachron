// Package cameraid is the camera identity shared by the device protocol, the
// Unix IPC protocol, and the proxy MJPG protocol. It has no wire codec of its
// own. Each codec still writes the id as four big-endian bytes.
package cameraid

import (
	"fmt"
	"strconv"
)

// CameraID identifies one camera. It is a named uint32 so a payload size
// cannot be passed where a camera id belongs.
//
// The width is four big-endian bytes on every wire format that carries it.
type CameraID uint32

// String returns the decimal text used for HTTP ids, logs, and registry keys.
func (id CameraID) String() string { return strconv.FormatUint(uint64(id), 10) }

// ParseCameraID is the inverse of String. It has no production caller. HTTP
// handlers must not start using it in a drive-by edit.
func ParseCameraID(s string) (CameraID, error) {
	n, err := strconv.ParseUint(s, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid camera id %q: %w", s, err)
	}
	return CameraID(n), nil
}
