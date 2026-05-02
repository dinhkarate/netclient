package daemon

import (
	"errors"
	"os"

	"github.com/dinhkarate/netclient/ncutils"
	"golang.org/x/exp/slog"
)

// setupInitd - sets up initd daemon
func setupInitd() error {
	service := `#!/bin/sh /etc/rc.common
	START=99
	STOP=99
	USE_PROCD=1
	
	start_service() {
        procd_open_instance
        procd_set_param command /sbin/fomiclient daemon
        procd_set_param stdout 1
        procd_set_param stderr 1
        procd_close_instance
}
`
	bytes := []byte(service)
	if err := os.WriteFile("/etc/init.d/fomiclient", bytes, 0755); err != nil {
		slog.Debug("error writing initd service file", "error", err)
		return err
	}
	if _, err := ncutils.RunCmd("/etc/init.d/fomiclient enable", false); err != nil {
		slog.Debug("error enabling initd service", "error", err)
		return err
	}
	return nil
}

// startInitd - starts initd daemon
func startInitd() error {
	slog.Info("starting fomiclient service")
	_, err := ncutils.RunCmd("/etc/init.d/fomiclient start", true)
	return err
}

// stopInitd - stops initd daemon
func stopInitd() error {
	if !ncutils.FileExists("/etc/init.d/fomiclient") {
		// Service file doesn't exist, nothing to stop
		return nil
	}
	slog.Info("stopping fomiclient service")
	_, err := ncutils.RunCmd("/etc/init.d/fomiclient stop", true)
	return err
}

// restartInitd - restarts initd daemon
func restartInitd() error {
	slog.Info("restarting fomiclient service")
	_, err := ncutils.RunCmd("/etc/init.d/fomiclient restart", true)
	return err
}

// removeInitd - removes initd daemon
func removeInitd() error {
	var faults string
	if _, err := ncutils.RunCmd("/etc/init.d/fomiclient disable", true); err != nil {
		faults = faults + err.Error()
	}
	if ncutils.FileExists("/etc/init.d/fomiclient") {
		if err := os.Remove("/etc/init.d/fomiclient"); err != nil {
			slog.Info("Error removing /etc/init.d/fomiclient. Please investigate.")
			faults = faults + err.Error()
		}
	}
	if faults != "" {
		return errors.New(faults)
	}
	return nil
}
