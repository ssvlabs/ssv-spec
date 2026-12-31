package valcheckcontribution

import (
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// contributions returns a copy of the testing contributions, which are the testing duty's: one per subcommittee,
// each of the duty's slot.
func contributions() types.Contributions {
	return testingutils.TestingContributionsDataForSlot(testingutils.TestingSyncCommitteeContributionDuty.Slot)
}

// valueOf returns the testing duty's value with the contributions.
func valueOf(contributions types.Contributions) []byte {
	dataSSZ, err := contributions.MarshalSSZ()
	if err != nil {
		panic(err.Error())
	}
	byts, err := (&types.ValidatorConsensusData{
		Duty:    testingutils.TestingSyncCommitteeContributionDuty,
		Version: gloas.DataVersionGloas,
		DataSSZ: dataSSZ,
	}).Encode()
	if err != nil {
		panic(err.Error())
	}
	return byts
}
