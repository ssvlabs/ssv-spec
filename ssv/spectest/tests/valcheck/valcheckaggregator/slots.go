package valcheckaggregator

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/valcheck"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// Slots tests the two slot rules of the aggregator value check: the value's duty slot is the running duty's, and
// the aggregate's attestation is of the duty's slot. DutySlot drives the running-slot provider, and each rejected
// case breaks one rule only.
func Slots() tests.SpecTest {
	version := gloas.DataVersionGloas
	dutySlot := testingutils.TestingAggregatorDuty(version).Slot
	// input returns the aggregator value with the aggregate's attestation moved to aggregateSlot.
	input := func(aggregateSlot phase0.Slot) []byte {
		aggregateAndProof := testingutils.TestingGloasAggregateAndProofV(testingutils.TestingValidatorIndex, version)
		aggregateAndProof.Aggregate.Data.Slot = aggregateSlot
		dataSSZ, err := aggregateAndProof.MarshalSSZ()
		if err != nil {
			panic(err.Error())
		}
		consensusData := testingutils.TestAggregatorConsensusData(version)
		consensusData.DataSSZ = dataSSZ
		byts, err := consensusData.Encode()
		if err != nil {
			panic(err.Error())
		}
		return byts
	}

	return valcheck.NewMultiSpecTest(
		"aggregator value check slots",
		testdoc.ValCheckAggregatorSlotsDoc,
		[]*valcheck.SpecTest{
			{
				Name:       "slots match",
				Network:    types.BeaconTestNetwork,
				RunnerRole: types.RoleAggregator,
				DutySlot:   dutySlot,
				Input:      input(dutySlot),
			},
			{
				Name:              "duty slot does not match running slot",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleAggregator,
				DutySlot:          dutySlot + 1,
				Input:             input(dutySlot),
				ExpectedErrorCode: types.AggregatorDutySlotMismatchErrorCode,
			},
			{
				Name:              "aggregate slot does not match duty slot",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleAggregator,
				DutySlot:          dutySlot,
				Input:             input(dutySlot + 1),
				ExpectedErrorCode: types.AggregatorAggregateSlotMismatchErrorCode,
			},
			{
				Name:              "aggregate slot below duty slot",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleAggregator,
				DutySlot:          dutySlot,
				Input:             input(dutySlot - 1),
				ExpectedErrorCode: types.AggregatorAggregateSlotMismatchErrorCode,
			},
		},
	)
}
