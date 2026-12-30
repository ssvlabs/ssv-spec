package spectest

import (
	"testing"

	"github.com/ssvlabs/ssv-spec/p2p/spectest/tests/msgvalidation"
)

type SpecTest interface {
	TestName() string
	Run(t *testing.T)
}

var AllTests = []SpecTest{
	msgvalidation.PTCAttesterMessages(),
	msgvalidation.PTCAttesterFork(),
	msgvalidation.PTCAttesterArrival(),
	msgvalidation.PTCAttesterDuty(),
	msgvalidation.PTCAttesterRepeat(),
	msgvalidation.PTCAttesterDutiesPerEpoch(),
	msgvalidation.PTCAttesterSlotAdvanced(),

	msgvalidation.ProposerPreferencesMessages(),
	msgvalidation.ProposerPreferencesFork(),
	msgvalidation.ProposerPreferencesArrival(),
	msgvalidation.ProposerPreferencesDuty(),
	msgvalidation.ProposerPreferencesSlotOrder(),
	msgvalidation.ProposerPreferencesDutiesPerEpoch(),
	msgvalidation.ProposerPreferencesRootBudget(),

	msgvalidation.RequestAuthMessages(),
	msgvalidation.RequestAuthRootBudget(),
	msgvalidation.RequestAuthDuty(),

	msgvalidation.SignerState(),

	msgvalidation.ProposerPostConsensus(),
	msgvalidation.SyncCommitteeContributionPartialSigs(),
	msgvalidation.ValidatorRegistrationFork(),
	msgvalidation.FullDataSize(),
}
