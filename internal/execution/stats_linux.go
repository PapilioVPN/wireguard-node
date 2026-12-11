package execution

import "errors"

func (k *Kernel) InterfaceBytes(id Link) (uint64, uint64, error) {
	link, err := k.owned(id)
	if err != nil {
		return 0, 0, err
	}
	if link == nil {
		return 0, 0, ErrLinkMissing
	}
	counters := link.Attrs().Statistics
	if counters == nil {
		return 0, 0, errors.New("owned interface counters unavailable")
	}
	return counters.RxBytes, counters.TxBytes, nil
}
