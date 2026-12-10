package valcheckaggregator

import (
	"github.com/OffchainLabs/go-bitfield"

	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/valcheck"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// electraMaxAggregationBits is the bound on an Electra attestation's aggregation bits:
// MAX_VALIDATORS_PER_COMMITTEE * MAX_COMMITTEES_PER_SLOT.
const electraMaxAggregationBits = 131072

// LongAggregationBits tests that the aggregate is decoded as the Gloas attestation (SIP #94 §2), whose
// aggregation bits are a progressive bitlist with no bound of its own: an aggregate one bit longer than an
// Electra attestation may be is accepted. A value check that still decodes the Electra container rejects it.
func LongAggregationBits() tests.SpecTest {
	version := gloas.DataVersionGloas
	aggregateAndProof := testingutils.TestingGloasAggregateAndProofV(testingutils.TestingValidatorIndex, version)
	aggregateAndProof.Aggregate.AggregationBits = bitfield.NewBitlist(electraMaxAggregationBits + 1)
	dataSSZ, err := aggregateAndProof.MarshalSSZ()
	if err != nil {
		panic(err.Error())
	}

	consensusData := testingutils.TestAggregatorConsensusData(version)
	consensusData.DataSSZ = dataSSZ
	input, err := consensusData.Encode()
	if err != nil {
		panic(err.Error())
	}

	return valcheck.NewMultiSpecTest(
		"aggregator value check long aggregation bits",
		testdoc.ValCheckAggregatorLongAggregationBitsDoc,
		[]*valcheck.SpecTest{
			{
				Name:       "one bit over the electra bound",
				Network:    types.BeaconTestNetwork,
				RunnerRole: types.RoleAggregator,
				Input:      input,
			},
		},
	)
}
