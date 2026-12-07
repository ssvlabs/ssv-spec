package ssv

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"
)

// GasLimitScheduleEntry is one entry of a network's gas-limit schedule, in the format of EIP-8261's
// GAS_LIMIT_SCHEDULE: from Epoch on, GasLimit is the target gas limit a proposer preference signs when the
// operator has configured none (SIP #94 §5). The schedule is network config, the same for every operator, and the
// runner takes it as given.
type GasLimitScheduleEntry struct {
	Epoch    phase0.Epoch
	GasLimit uint64
}

// scheduledGasLimit returns the gas limit of the schedule's latest entry that is not after epoch, as EIP-8261's
// get_scheduled_gas_limit does, and false when there is none. The entries may be listed in any order.
func scheduledGasLimit(schedule []GasLimitScheduleEntry, epoch phase0.Epoch) (uint64, bool) {
	var latest *GasLimitScheduleEntry
	for i := range schedule {
		if entry := &schedule[i]; entry.Epoch <= epoch && (latest == nil || entry.Epoch > latest.Epoch) {
			latest = entry
		}
	}
	if latest == nil {
		return 0, false
	}
	return latest.GasLimit, true
}
