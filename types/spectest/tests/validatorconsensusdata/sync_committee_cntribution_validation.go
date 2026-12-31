package validatorconsensusdata

import (
	"github.com/attestantio/go-eth2-client/spec"

	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// SyncCommitteeContributionValidation tests a valid consensus data with sync committee contrib.
func SyncCommitteeContributionValidation() *ValidatorConsensusDataTest {
	return NewValidatorConsensusDataTest(
		"sync committee contribution valid",
		testdoc.ValidatorConsensusDataTestSyncCommitteeContributionValidationDoc,
		*testingutils.TestSyncCommitteeContributionConsensusData,
		0,
	)
}

// SyncCommitteeContributionNonGloasVersion tests that a sync committee contribution consensus data whose Version is
// not Gloas is rejected, even though its contributions decode.
func SyncCommitteeContributionNonGloasVersion() *ValidatorConsensusDataTest {
	cd := *testingutils.TestSyncCommitteeContributionConsensusData
	cd.Version = spec.DataVersionElectra

	return NewValidatorConsensusDataTest(
		"sync committee contribution non-gloas version",
		testdoc.ValidatorConsensusDataTestSyncCommitteeContributionNonGloasVersionDoc,
		cd,
		types.UnknownVersionErrorCode,
	)
}
