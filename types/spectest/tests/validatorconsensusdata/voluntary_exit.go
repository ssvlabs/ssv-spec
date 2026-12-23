package validatorconsensusdata

import (
	"github.com/ssvlabs/ssv-spec/types/gloas"

	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// VoluntaryExit tests an invalid consensus data for voluntary exit (has no consensus data)
func VoluntaryExit() *ValidatorConsensusDataTest {

	dataByts, err := testingutils.TestingVoluntaryExit.MarshalSSZ()
	if err != nil {
		panic(err.Error())
	}

	cd := types.ValidatorConsensusData{
		Duty:    testingutils.TestingVoluntaryExitDuty,
		Version: gloas.DataVersionGloas,
		DataSSZ: dataByts,
	}

	return NewValidatorConsensusDataTest(
		"voluntary exit",
		testdoc.ValidatorConsensusDataTestVoluntaryExitDoc,
		cd,
		types.ValidatorExitNoConsensusDataErrorCode,
	)
}
