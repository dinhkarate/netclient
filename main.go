//go:generate goversioninfo -icon=resources/windows/netclient.ico -manifest=resources/windows/netclient.exe.manifest.xml -64=true -o=fomiclient.syso

/*
Copyright © 2022 Netmaker Team <info@netmaker.io>
*/
package main

import (
	"github.com/dinhkarate/netclient/cmd"
	"github.com/dinhkarate/netclient/config"
)

// TODO: use -ldflags to set the right version at build time
var version = "v1.5.1"

func main() {
	config.SetVersion(version)
	cmd.Execute()
}
