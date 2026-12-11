package execution

import (
	"errors"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

var ErrLinkMissing = errors.New("owned_interface_missing")

// ApplyPeers applies a targeted set of native peer writes to an owned link.
// A returned error can mean some writes were applied by the kernel.
func (k *Kernel) ApplyPeers(id Link, writes []wgtypes.PeerConfig) error {
	if err := k.requireOwned(id); err != nil {
		return err
	}
	if len(writes) == 0 {
		return nil
	}
	return k.wg.ConfigureDevice(id.Name, wgtypes.Config{Peers: writes})
}

func (k *Kernel) ObservePeers(id Link) ([]wgtypes.Peer, error) {
	if err := k.requireOwned(id); err != nil {
		return nil, err
	}
	device, err := k.wg.Device(id.Name)
	if err != nil {
		return nil, err
	}
	return device.Peers, nil
}

func (k *Kernel) requireOwned(id Link) error {
	link, err := k.owned(id)
	if err != nil {
		return err
	}
	if link == nil {
		return ErrLinkMissing
	}
	return nil
}
