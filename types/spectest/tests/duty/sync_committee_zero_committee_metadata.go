package duty

import (
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// SyncCommitteeZeroCommitteeMetadata tests that sync committee roles accept zero CommitteeLength and ValidatorCommitteeIndex
func SyncCommitteeZeroCommitteeMetadata() *ValidationTest {
	syncCommittee := testingutils.TestingSyncCommitteeDuty(gloas.DataVersionGloas).ValidatorDuties[0]
	contribution := testingutils.TestingSyncCommitteeContributionDuty

	duties := []*types.ValidatorDuty{syncCommittee, &contribution}
	for _, duty := range duties {
		duty.CommitteeLength = 0
		duty.ValidatorCommitteeIndex = 0
	}

	return NewValidationTest(
		"sync committee zero committee metadata",
		testdoc.ValidatorDutyValidationSyncCommitteeZeroCommitteeMetadataDoc,
		duties,
		0,
	)
}
