package valcheckaggregator

import (
	"fmt"

	"github.com/OffchainLabs/go-bitfield"

	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/valcheck"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// ValueSize tests the size bound of the aggregator value check (types.MaxAggregatorValueSize): a value of that
// size is accepted, and one a byte larger is rejected though it decodes, as a Gloas aggregate's aggregation bits
// have no bound of their own. The bound is the one message validation sets on an aggregator's full data.
func ValueSize() tests.SpecTest {
	return valcheck.NewMultiSpecTest(
		"aggregator value check value size",
		testdoc.ValCheckAggregatorValueSizeDoc,
		[]*valcheck.SpecTest{
			{
				Name:       "at the limit",
				Network:    types.BeaconTestNetwork,
				RunnerRole: types.RoleAggregator,
				Input:      aggregatorValueOfSize(types.MaxAggregatorValueSize),
			},
			{
				Name:              "one byte over the limit",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleAggregator,
				Input:             aggregatorValueOfSize(types.MaxAggregatorValueSize + 1),
				ExpectedErrorCode: types.AggregatorValueTooBigErrorCode,
			},
		},
	)
}

// aggregatorValueOfSize returns the testing aggregator value, with its aggregation bits lengthened so that it
// encodes in size bytes.
func aggregatorValueOfSize(size int) []byte {
	version := gloas.DataVersionGloas
	encode := func(aggregationBitsBytes int) []byte {
		aggregateAndProof := testingutils.TestingGloasAggregateAndProofV(testingutils.TestingValidatorIndex, version)
		// A bitlist of n bits takes n/8 + 1 bytes, the delimiter bit included.
		aggregateAndProof.Aggregate.AggregationBits = bitfield.NewBitlist(uint64(aggregationBitsBytes)*8 - 1)
		dataSSZ, err := aggregateAndProof.MarshalSSZ()
		if err != nil {
			panic(err.Error())
		}
		consensusData := testingutils.TestAggregatorConsensusData(version)
		consensusData.DataSSZ = dataSSZ
		value, err := consensusData.Encode()
		if err != nil {
			panic(err.Error())
		}
		return value
	}

	value := encode(size - len(encode(1)) + 1)
	if len(value) != size {
		panic(fmt.Sprintf("aggregator value of %d bytes, want %d", len(value), size))
	}
	return value
}
