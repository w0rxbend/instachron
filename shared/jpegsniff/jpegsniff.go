// Package jpegsniff checks the four marker bytes of a JPEG. It does not decode
// or re-encode an image.
package jpegsniff

// JPEG files begin with the Start Of Image marker and end with the End Of Image
// marker.
const (
	markerSOI0, markerSOI1 = 0xFF, 0xD8
	markerEOI0, markerEOI1 = 0xFF, 0xD9
)

// LooksLikeJPEG reports whether payload starts with the JPEG Start Of Image
// marker and ends with the End Of Image marker.
//
// This is a cheap sanity check, not a validation. A truncated frame whose tail
// is still the End Of Image marker still passes.
func LooksLikeJPEG(payload []byte) bool {
	if len(payload) < 4 {
		return false
	}
	return payload[0] == markerSOI0 &&
		payload[1] == markerSOI1 &&
		payload[len(payload)-2] == markerEOI0 &&
		payload[len(payload)-1] == markerEOI1
}
