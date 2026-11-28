module github.com/Code-Hex/Neo-cowsay/cmd/v2

go 1.16

require (
	github.com/Code-Hex/Neo-cowsay/v2 v2.0.3
	github.com/Code-Hex/go-wordwrap v1.0.0
	github.com/google/go-cmp v0.6.0
	github.com/jessevdk/go-flags v1.5.0
	github.com/ktr0731/go-fuzzyfinder v0.5.1
	github.com/mattn/go-colorable v0.1.11
	github.com/mattn/go-runewidth v0.0.15
	github.com/rivo/uniseg v0.2.0
	golang.org/x/sys v0.1.0 // indirect
	golang.org/x/term v0.1.0
	golang.org/x/text v0.4.0 // indirect
)

replace github.com/Code-Hex/Neo-cowsay/v2 => ../
