module github.com/vulnix0x4/a-better-antivirus/cmd/aba-native

go 1.27.4

replace github.com/vulnix0x4/a-better-antivirus => ../..

require (
	github.com/lxn/walk v0.0.0-20210112085537-c389da54e794
	github.com/vulnix0x4/a-better-antivirus v0.0.0
	golang.org/x/sys v0.50.0
)

require (
	github.com/godbus/dbus/v5 v5.2.4 // indirect
	github.com/lxn/win v0.0.0-20210218163916-a377121e959e // indirect
	golang.org/x/net v0.33.0 // indirect
	gopkg.in/Knetic/govaluate.v3 v3.0.0 // indirect
	honnef.co/go/tools v0.8.2 // indirect
)
