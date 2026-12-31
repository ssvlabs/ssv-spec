package validatorconsensusdata

import (
	"github.com/ssvlabs/ssv-spec/types/gloas"

	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// InvalidSyncCommitteeContributionValidation tests an invalid consensus data with sync committee contrib.
func InvalidSyncCommitteeContributionValidation() *ValidatorConsensusDataTest {

	cdCopy := *testingutils.TestSyncCommitteeContributionConsensusData
	cd := &cdCopy
	cd.DataSSZ = testingutils.TestingAttestationDataBytes(gloas.DataVersionGloas)

	return NewValidatorConsensusDataTest(
		"invalid sync committee contribution",
		testdoc.ValidatorConsensusDataTestInvalidSyncCommitteeContributionDoc,
		*cd,
		types.UnmarshalSSZErrorCode,
	)
}
