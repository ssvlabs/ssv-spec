package preconsensus

import (
	"github.com/attestantio/go-eth2-client/spec"
	"github.com/ssvlabs/ssv-spec/ssv"

	"github.com/ssvlabs/ssv-spec/types/testingutils"
	"github.com/ssvlabs/ssv-spec/types/testingutils/comparable"
)

// noRunningDutySyncCommitteeContributionSC returns state comparison object for the NoRunningDuty SyncCommitteeContribution versioned spec test
func noRunningDutySyncCommitteeContributionSC() *comparable.StateComparison {
	ks := testingutils.Testing4SharesSet()

	return &comparable.StateComparison{
		ExpectedState: func() ssv.Runner {
			return testingutils.SyncCommitteeContributionRunner(ks)
		}(),
	}
}

func noRunningDutyVoluntaryExitSC() *comparable.StateComparison {
	ks := testingutils.Testing4SharesSet()

	return &comparable.StateComparison{
		ExpectedState: func() ssv.Runner {
			return testingutils.VoluntaryExitRunner(ks)
		}(),
	}
}

// noRunningDutyProposerSC returns state comparison object for the NoRunningDuty Proposer versioned spec test
func noRunningDutyProposerSC(version spec.DataVersion) *comparable.StateComparison {
	ks := testingutils.Testing4SharesSet()

	return &comparable.StateComparison{
		ExpectedState: func() ssv.Runner {
			return testingutils.ProposerRunner(ks)
		}(),
	}
}
