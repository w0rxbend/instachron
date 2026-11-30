// Package imageutil re-encodes and downsizes JPEG frames. Marker sniffing lives
// in jpegsniff so a caller that only checks SOI and EOI does not import imaging.
package imageutil

import (
	"bytes"
	"image"

	"github.com/disintegration/imaging"
)

// EncodeJPEG encodes img as a JPEG at the given quality (1-100), using buf as
// scratch space, and returns the encoded bytes.
//
// buf is expected to come from a sync.Pool so that a busy service does not
// allocate a fresh buffer for every frame. That is also why the returned slice
// is a copy rather than buf.Bytes(): once buf goes back into the pool another
// goroutine may reset and overwrite it, which would corrupt a frame that is
// still on its way to a client. The copy is what makes the result safe to hold.
func EncodeJPEG(img image.Image, quality int, buf *bytes.Buffer) ([]byte, error) {
	buf.Reset()
	if err := imaging.Encode(buf, img, imaging.JPEG, imaging.JPEGQuality(quality)); err != nil {
		return nil, err
	}
	out := make([]byte, buf.Len())
	copy(out, buf.Bytes())
	return out, nil
}

// CapResolution downsizes img so that neither dimension exceeds maxW or maxH,
// preserving the aspect ratio by scaling both dimensions by whichever of the
// two limits binds first. An image already within both limits is returned
// unchanged, with no copy and no resampling.
func CapResolution(img image.Image, maxW, maxH int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= maxW && h <= maxH {
		return img
	}
	scale := min(float64(maxW)/float64(w), float64(maxH)/float64(h))
	return imaging.Resize(img, int(float64(w)*scale), int(float64(h)*scale), imaging.Lanczos)
}
