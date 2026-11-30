package cameraid_test

import (
	"math"
	"strings"
	"testing"

	"github.com/w0rxbend/instachron/shared/cameraid"
)

func TestStringIsDecimal(t *testing.T) {
	if got := cameraid.CameraID(0).String(); got != "0" {
		t.Fatalf("String(0) = %q", got)
	}
	if got := cameraid.CameraID(17).String(); got != "17" {
		t.Fatalf("String(17) = %q", got)
	}
}

func TestParseCameraIDRoundTrip(t *testing.T) {
	for _, id := range []cameraid.CameraID{0, 17} {
		got, err := cameraid.ParseCameraID(id.String())
		if err != nil {
			t.Fatalf("ParseCameraID(%q) returned error: %v", id.String(), err)
		}
		if got != id {
			t.Fatalf("ParseCameraID(%q) = %d, want %d", id.String(), got, id)
		}
	}
}

func TestParseCameraIDRejectsEmptyAndOverflow(t *testing.T) {
	for _, raw := range []string{"", "4294967296"} {
		_, err := cameraid.ParseCameraID(raw)
		if err == nil {
			t.Fatalf("ParseCameraID(%q) returned nil", raw)
		}
		if !strings.Contains(err.Error(), "invalid camera id") {
			t.Fatalf("ParseCameraID(%q) error = %v", raw, err)
		}
	}
	if math.MaxUint32 != 4294967295 {
		t.Fatal("overflow fixture drifted from MaxUint32")
	}
}
