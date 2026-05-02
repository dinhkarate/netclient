package functions

import (
	"fmt"

	"github.com/dinhkarate/netclient/config"
	"github.com/dinhkarate/netclient/daemon"
	"github.com/gravitl/netmaker/models"
)

// Push - updates server with new host config
func Push(restart bool) error {
	server := config.GetServer(config.CurrServer)
	if server != nil {
		if err := hostServerUpdate(models.HostUpdate{Action: models.UpdateHost}); err != nil {
			return err
		}
	}
	if err := config.WriteNetclientConfig(); err != nil {
		return err
	}
	if restart {
		if err := daemon.Restart(); err != nil {
			if err := daemon.Start(); err != nil {
				return fmt.Errorf("daemon restart failed %w", err)
			}
		}
	}

	return nil
}
