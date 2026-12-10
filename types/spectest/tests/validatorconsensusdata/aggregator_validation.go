package validatorconsensusdata

import (
	"github.com/attestantio/go-eth2-client/spec"

	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// AggregatorValidation tests a valid consensus data with a Gloas AggregateAndProof
func AggregatorValidation() *ValidatorConsensusDataTest {
	return NewValidatorConsensusDataTest(
		"aggregator valid",
		testdoc.ValidatorConsensusDataTestAggregatorValidationDoc,
		*testingutils.TestAggregatorConsensusData(gloas.DataVersionGloas),
		0,
	)
}

// AggregatorNonGloasVersion tests that an aggregator consensus data whose Version is not Gloas is rejected, even
// though its AggregateAndProof decodes.
func AggregatorNonGloasVersion() *ValidatorConsensusDataTest {
	cd := testingutils.TestAggregatorConsensusData(gloas.DataVersionGloas)
	cd.Version = spec.DataVersionElectra

	return NewValidatorConsensusDataTest(
		"aggregator non-gloas version",
		testdoc.ValidatorConsensusDataTestAggregatorNonGloasVersionDoc,
		*cd,
		types.UnknownVersionErrorCode,
	)
}
