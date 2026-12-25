package validatorconsensusdata

import (
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// InvalidAggregatorValidation tests an invalid consensus data with AggregateAndProof
func InvalidAggregatorValidation() *ValidatorConsensusDataTest {

	cd := testingutils.TestAggregatorConsensusData(gloas.DataVersionGloas)

	cd.DataSSZ = testingutils.TestingSyncCommitteeBlockRoot[:]

	return NewValidatorConsensusDataTest(
		"invalid aggregator data",
		testdoc.ValidatorConsensusDataTestInvalidAggregatorDoc,
		*cd,
		types.UnmarshalSSZErrorCode,
	)
}
