module localrdp

go 1.27.3

require (
	github.com/egoist/mygo v0.7.4
	github.com/lxn/win v0.0.0-20210218163916-a377121e959e
	golang.org/x/sys v0.48.0
)

require (
	github.com/ProtonMail/go-crypto v1.4.1 // indirect
	github.com/cloudflare/circl v1.6.2 // indirect
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/klauspost/compress v1.18.6 // indirect
	github.com/ulikunitz/xz v0.5.15 // indirect
	go.digitalxero.dev/rpm v0.3.4 // indirect
	golang.org/x/crypto v0.57.0 // indirect
	golang.org/x/image v0.46.0 // indirect
	golang.org/x/net v0.59.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)

tool github.com/egoist/mygo/cmd/mygo

// Our fork of mygo (the branch my-go-custom-gtk3): one mygo for the whole
// workspace, so the library and `go tool mygo` are the ones wt-go builds on.
replace github.com/egoist/mygo => github.com/KiLiMe/mygo v0.9.1-0.20261204082120-680cb128acef
