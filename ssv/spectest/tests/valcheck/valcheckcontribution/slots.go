package valcheckcontribution

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/valcheck"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// Slots tests the two slot rules of the sync committee contribution value check: the value's duty slot is the
// running duty's, and each contribution is of the duty's slot. DutySlot drives the running-slot provider. Each
// rejected case breaks one rule only, and each rule is broken from either side.
func Slots() tests.SpecTest {
	dutySlot := testingutils.TestingSyncCommitteeContributionDuty.Slot
	// input returns the value with its last contribution moved to lastContributionSlot.
	input := func(lastContributionSlot phase0.Slot) []byte {
		contributions := contributions()
		contributions[len(contributions)-1].Contribution.Slot = lastContributionSlot
		return valueOf(contributions)
	}

	return valcheck.NewMultiSpecTest(
		"sync committee contribution value check slots",
		testdoc.ValCheckContributionSlotsDoc,
		[]*valcheck.SpecTest{
			{
				Name:       "slots match",
				Network:    types.BeaconTestNetwork,
				RunnerRole: types.RoleSyncCommitteeContribution,
				DutySlot:   dutySlot,
				Input:      input(dutySlot),
			},
			{
				Name:              "duty slot below running slot",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleSyncCommitteeContribution,
				DutySlot:          dutySlot + 1,
				Input:             input(dutySlot),
				ExpectedErrorCode: types.SyncCommitteeContributionDutySlotMismatchErrorCode,
			},
			{
				Name:              "duty slot above running slot",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleSyncCommitteeContribution,
				DutySlot:          dutySlot - 1,
				Input:             input(dutySlot),
				ExpectedErrorCode: types.SyncCommitteeContributionDutySlotMismatchErrorCode,
			},
			{
				Name:              "contribution slot above duty slot",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleSyncCommitteeContribution,
				DutySlot:          dutySlot,
				Input:             input(dutySlot + 1),
				ExpectedErrorCode: types.SyncCommitteeContributionSlotMismatchErrorCode,
			},
			{
				Name:              "contribution slot below duty slot",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleSyncCommitteeContribution,
				DutySlot:          dutySlot,
				Input:             input(dutySlot - 1),
				ExpectedErrorCode: types.SyncCommitteeContributionSlotMismatchErrorCode,
			},
		},
	)
}
