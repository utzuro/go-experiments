package main

import (
	"os"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

func main() {
	path, found := launcher.LookPath()
	if !found {
		path = os.Getenv("ROD_BROWSER")
	}

	u := launcher.New().Bin(path).Headless(true).
		NoSandbox(true). // workaround for launching failure in Ubuntu 24.04
		MustLaunch()

	browser := rod.New().ControlURL(u).MustConnect()
	defer browser.MustClose()
}
