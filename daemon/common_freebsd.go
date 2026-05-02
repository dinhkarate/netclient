package daemon

import (
	"errors"
	"log"
	"os"
	"strings"
	"syscall"

	"github.com/dinhkarate/netclient/config"
	"github.com/dinhkarate/netclient/ncutils"
	"github.com/gravitl/netmaker/logger"
	"golang.org/x/exp/slog"
)

const ExecDir = "/sbin/"

// install -- sets up daemon for freebsd
func install() error {
	binarypath, err := os.Executable()
	if err != nil {
		return err
	}
	_, err = os.Stat("/etc/fomiclient")
	if os.IsNotExist(err) {
		if err := os.MkdirAll("/etc/fomiclient", 0775); err != nil {
			return err
		}
		if err := os.Chmod(config.GetNetclientPath(), 0775); err != nil {
			logger.Log(0, "error updating permissions for /etc/fomiclient", err.Error())
		}
	} else if err != nil {
		log.Println("couldnt find or create /etc/fomiclient")
		return err
	}
	//install binary
	if ncutils.FileExists(ExecDir + "fomiclient") {
		logger.Log(0, "updating fomiclient binary in ", ExecDir)
	}
	err = ncutils.Copy(binarypath, ExecDir+"fomiclient")
	if err != nil {
		logger.Log(0, err.Error())
		return err
	}

	rcFile := `#!/bin/sh
#
# PROVIDE: fomiclient
# REQUIRE: LOGIN
# KEYWORD: shutdown

# Description:
#    This script runs fomiclient as a service as root on boot

# How to use:
#    Place this file in /usr/local/etc/rc.d/
#    Add fomiclient="YES" to /etc/rc.config.d/fomiclient
#    To pass args, add fomiclient_args="daemon" to /etc/rc.config.d/fomiclient

# Freebsd rc library
. /etc/rc.subr

# General Info
name="fomiclient"            # Safe name of program
program_name="fomiclient"   # Name of exec
title="fomiclient"          # Title to display in top/htop

# RC.config vars
load_rc_config $name      # Loading rc config vars
: ${fomiclient_enable="YES"}  # Default: enable fomiclient
: ${fomiclient_runAs="root"} # Default: Run Node-RED as root

# Freebsd Setup
rcvar=fomiclient_enable                   # Enables the rc.conf YES/NO flag

# Env Setup
#export HOME=$( getent passwd "$fomiclient_runAs" | cut -d: -f6 ) # Gets the home directory of the runAs user

# Command Setup
exec_path="/sbin/${program_name}" # Path to the fomiclient exec
output_file="/var/log/${program_name}.log" # Path to fomiclient logs

# Command
command="/usr/sbin/daemon"
command_args="-r -t ${title} -u ${fomiclient_runAs} -o ${output_file} ${exec_path} ${fomiclient_args}"

# Loading Config
load_rc_config ${name}
run_rc_command "$1"
`

	rcConfig := `fomiclient="YES"
fomiclient_args="daemon"`

	slog.Info("Installing fomiclient service files")
	rcbytes := []byte(rcFile)
	if err := os.WriteFile("/etc/rc.d/fomiclient", rcbytes, 0755); err != nil {
		return err
	}
	rcConfigbytes := []byte(rcConfig)
	if err := os.WriteFile("/etc/rc.conf.d/fomiclient", rcConfigbytes, 0644); err != nil {
		return err
	}
	return nil
}

// restart - restarts a system daemon via SIGHUP
func restart() error {
	return signalDaemon(syscall.SIGHUP)
}

func start() error {
	if status() {
		return errors.New("service already running")
	}
	service("start")
	if status() {
		return nil
	}
	return errors.New("failed to start service")
}

func stop() error {
	if !status() {
		return errors.New("service not running")
	}
	service("stop")
	if status() {
		return errors.New("failed to stop service")
	}
	return nil
}

func status() bool {
	out, _ := ncutils.RunCmd("service fomiclient status", false)
	if strings.Contains(out, "pid") {
		return true
	}
	return false
}

func hardRestart() error {
	return service("restart")
}

// service- accepts args to service fomiclient and applies
func service(command string) error {
	if _, err := ncutils.RunCmdFormatted("service fomiclient "+command, false); err != nil {
		return err
	}
	return nil
}

// cleanUp- removes config files and fomiclient binary
func cleanUp() error {
	var faults bool
	if _, err := ncutils.RunCmd("service fomiclient stop", false); err != nil {
		faults = true
		// manually kill the daemon
		signalDaemon(syscall.SIGTERM)
	}
	if err := removeFreebsdDaemon(); err != nil {
		faults = true
	}
	if err := os.RemoveAll(config.GetNetclientPath()); err != nil {
		logger.Log(1, "Removing fomiclient configs: ", err.Error())
		faults = true
	}
	if err := os.Remove(ExecDir + "fomiclient"); err != nil {
		logger.Log(1, "Removing fomiclient binary: ", err.Error())
		faults = true
	}
	if err := os.Remove("/var/log/fomiclient.log"); err != nil {
		logger.Log(1, "error removing fomiclient log file", err.Error())
		faults = true
	}
	if faults {
		return errors.New("error removing removing fomiclient files and configs")
	}
	return nil
}

// removeFreebsdDaemon - remove freebsd daemon
func removeFreebsdDaemon() error {
	var faults bool
	if ncutils.FileExists("/etc/rc.d/fomiclient") {
		err := os.Remove("/etc/rc.d/fomiclient")
		if err != nil {
			logger.Log(0, "Error removing /etc/rc.d/fomiclient. Please investigate.")
			faults = true
		}
	}
	if ncutils.FileExists("/etc/rc.conf.d/fomiclient") {
		err := os.Remove("/etc/rc.conf.d/fomiclient")
		if err != nil {
			faults = true
			logger.Log(0, "Error removing /etc/rc.conf.d/fomiclient. Please investigate.")
		}
	}
	if faults {
		return errors.New("error removing daemon")
	}
	return nil
}

// GetInitType - returns init type (not applicable for freebsd)
func GetInitType() config.InitType {
	return config.UnKnown
}
