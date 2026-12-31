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

// AggregatorIndex tests that the aggregator value check requires the aggregate and proof's aggregator_index to
// equal the duty's validator index (SIP #94 §2). The duty is the runner's own in every case, so only the
// aggregator index inside the aggregate and proof differs.
func AggregatorIndex() tests.SpecTest {
	version := gloas.DataVersionGloas
	input := func(aggregatorIndex phase0.ValidatorIndex) []byte {
		consensusData := testingutils.TestAggregatorConsensusData(version)
		consensusData.DataSSZ = testingutils.TestingGloasAggregateAndProofBytesV(aggregatorIndex, version)
		byts, err := consensusData.Encode()
		if err != nil {
			panic(err.Error())
		}
		return byts
	}

	return valcheck.NewMultiSpecTest(
		"aggregator value check aggregator index",
		testdoc.ValCheckAggregatorIndexDoc,
		[]*valcheck.SpecTest{
			{
				Name:       "aggregator index matches duty validator index",
				Network:    types.BeaconTestNetwork,
				RunnerRole: types.RoleAggregator,
				Input:      input(testingutils.TestingValidatorIndex),
			},
			{
				Name:              "aggregator index differs from duty validator index",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleAggregator,
				Input:             input(testingutils.TestingWrongValidatorIndex),
				ExpectedErrorCode: types.AggregatorIndexMismatchErrorCode,
			},
			{
				Name:              "aggregator index below duty validator index",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleAggregator,
				Input:             input(testingutils.TestingValidatorIndex - 1),
				ExpectedErrorCode: types.AggregatorIndexMismatchErrorCode,
			},
		},
	)
}
