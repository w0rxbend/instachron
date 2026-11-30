module github.com/w0rxbend/instachron/services/camera-recorder

go 1.22.5

require github.com/w0rxbend/instachron/shared/streamproto v0.0.0

require github.com/w0rxbend/instachron/shared/cameraid v0.0.0 // indirect

require (
	github.com/w0rxbend/instachron/shared/dropchan v0.0.0
	github.com/w0rxbend/instachron/shared/envconf v0.0.0
	github.com/w0rxbend/instachron/shared/jpegsniff v0.0.0
)

replace (
	github.com/w0rxbend/instachron/shared/cameraid => ../../shared/cameraid
	github.com/w0rxbend/instachron/shared/livefeed => ../../shared/livefeed
	github.com/w0rxbend/instachron/shared/mjpeg => ../../shared/mjpeg
	github.com/w0rxbend/instachron/shared/streamproto => ../../shared/streamproto
	github.com/w0rxbend/instachron/shared/webui => ../../shared/webui
)

replace github.com/w0rxbend/instachron/shared/envconf => ../../shared/envconf

replace github.com/w0rxbend/instachron/shared/jpegsniff => ../../shared/jpegsniff

replace github.com/w0rxbend/instachron/shared/dropchan => ../../shared/dropchan
