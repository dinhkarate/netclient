package daemon

import (
	"errors"
	"os"
	"syscall"

	"github.com/dinhkarate/netclient/ncutils"
	"golang.org/x/exp/slog"
)

var (
	LogFile = "/var/log/fomiclient.log"
)

// setupOpenRC - sets up openrc daemon
func setupOpenRC() error {
	service := `#!/sbin/openrc-run

description="fomiclient daemon"
pidfile="/var/run/fomiclient.pid"
RC_SVCNAME="fomiclient"
command="/sbin/fomiclient"
command_args="daemon"
command_user="root"
supervisor="supervise-daemon"
respawn_max=3
respawn_period=10
output_log="/var/log/fomiclient.log"
error_log="/var/log/fomiclient.log"
depend() {
	after firewall
}

`
	bytes := []byte(service)
	if err := os.WriteFile("/etc/init.d/fomiclient", bytes, 0755); err != nil {
		return err
	}
	if _, err := os.Stat(LogFile); err != nil {
		if os.IsNotExist(err) {
			if err := os.WriteFile(LogFile, []byte("--------------------"), 0644); err != nil {
				return err
			}
		}
	}
	if _, err := ncutils.RunCmd("/sbin/rc-update add fomiclient default", false); err != nil {
		return err
	}
	return nil
}

func startOpenRC() error {
	slog.Info("starting fomiclient service")
	_, err := ncutils.RunCmd("/sbin/rc-service fomiclient start -N", false)
	return err
}

func stopOpenRC() error {
	if !ncutils.FileExists("/etc/init.d/fomiclient") {
		// Service file doesn't exist, nothing to stop
		return nil
	}
	slog.Info("stopping fomiclient service")
	_, err := ncutils.RunCmd("/sbin/rc-service fomiclient stop -s", false)
	return err
}

func restartOpenRC() error {
	slog.Info("restarting fomiclient service")
	if isDaemonProcess {
		// Inside the daemon: self-signal for a soft restart via the main loop.
		// Using os.Getpid() directly avoids the PID file which supervise-daemon
		// may have overwritten with its own PID.
		return syscall.Kill(os.Getpid(), syscall.SIGHUP)
	}
	// From a CLI process: go through the service manager so supervise-daemon
	// properly cycles the daemon.
	_, err := ncutils.RunCmd("/sbin/rc-service fomiclient restart", false)
	return err
}

func removeOpenRC() error {
	var faults string
	if _, err := ncutils.RunCmd("/sbin/rc-update del fomiclient -a", false); err != nil {
		faults = faults + err.Error()
	}
	if ncutils.FileExists("/etc/init.d/fomiclient") {
		if err := os.Remove("/etc/init.d/fomiclient"); err != nil {
			faults = faults + err.Error()
		}
	}
	if faults != "" {
		return errors.New(faults)
	}
	return nil
}
