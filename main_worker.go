//go:build js && wasm

package main

import (
	workers "github.com/syumai/workers-go"
	"github.com/syumai/workers-go/cloudflare"
)

func main() {
	getenv = cloudflare.Getenv // secret های Worker
	workers.Serve(newMux())
}
