package validatorconsensusdata

import (
	"github.com/ssvlabs/ssv-spec/types/gloas"

	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// SyncCommitteeContributionNoJustifications tests an invalid consensus data with no sync committee contribution pre-consensus justifications
func SyncCommitteeContributionNoJustifications() *ValidatorConsensusDataTest {

	// To-do: add error when pre-consensus justification check is added.

	cd := types.ValidatorConsensusData{
		Duty:    testingutils.TestingSyncCommitteeContributionDuty,
		Version: gloas.DataVersionGloas,
		DataSSZ: testingutils.TestingContributionsDataBytes,
	}

	return NewValidatorConsensusDataTest(
		"sync committee contribution with no pre-consensus justification",
		testdoc.ValidatorConsensusDataTestSyncCommitteeContributionNoJustificationsDoc,
		cd,
		0,
	)
}
