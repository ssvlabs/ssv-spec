package validatorconsensusdata

import (
	"github.com/attestantio/go-eth2-client/spec"

	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// InvalidSyncCommitteeContributionValidation tests an invalid consensus data with sync committee contrib.
func InvalidSyncCommitteeContributionValidation() *ValidatorConsensusDataTest {

	cdCopy := *testingutils.TestSyncCommitteeContributionConsensusData
	cd := &cdCopy
	cd.DataSSZ = testingutils.TestingAttestationDataBytes(spec.DataVersionPhase0)

	return NewValidatorConsensusDataTest(
		"invalid sync committee contribution",
		testdoc.ValidatorConsensusDataTestInvalidSyncCommitteeContributionDoc,
		*cd,
		types.UnmarshalSSZErrorCode,
	)
}
