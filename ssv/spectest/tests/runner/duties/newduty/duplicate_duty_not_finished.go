package newduty

import (
	"fmt"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/ssv"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// DuplicateDutyNotFinished is a test that runs the following scenario:
// - Runner is assigned a duty
// - Runner doesn't finish the duty
// - Runner is assigned the same duty again
func DuplicateDutyNotFinished() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()

	notFinishRunner := func(r ssv.Runner, duty types.Duty) ssv.Runner {
		r.GetBaseRunner().State = ssv.NewRunnerState(3, duty)
		r.GetBaseRunner().State.RunningInstance = qbft.NewInstance(
			r.GetBaseRunner().QBFTController.GetConfig(),
			r.GetBaseRunner().QBFTController.CommitteeMember,
			r.GetBaseRunner().QBFTController.Identifier,
			qbft.Height(duty.DutySlot()),
			r.GetBaseRunner().QBFTController.OperatorSigner)
		r.GetBaseRunner().QBFTController.StoredInstances = append(r.GetBaseRunner().QBFTController.StoredInstances, r.GetBaseRunner().State.RunningInstance)
		r.GetBaseRunner().QBFTController.Height = qbft.Height(duty.DutySlot())
		return r
	}

	// notFinishTaskRunner is a helper function that starts a task runner without finishing it, and returns it
	// task is a duty that runs no consensus, e.g. voluntary exit
	notFinishTaskRunner := func(r ssv.Runner, duty *types.ValidatorDuty) ssv.Runner {
		r.GetBaseRunner().State = ssv.NewRunnerState(3, duty)
		return r
	}

	expectedErrorCode := types.DutyAlreadyPassedErrorCode

	multiSpecTest := NewMultiStartNewRunnerDutySpecTest(
		"duplicate duty not finished",
		testdoc.NewDutyDuplicateDutyNotFinishedDoc,
		[]*StartNewRunnerDutySpecTest{
			{
				Name:                    "sync committee aggregator",
				Runner:                  notFinishRunner(testingutils.SyncCommitteeContributionRunner(ks), &testingutils.TestingSyncCommitteeContributionDuty),
				Duty:                    &testingutils.TestingSyncCommitteeContributionDuty,
				Threshold:               ks.Threshold,
				PostDutyRunnerStateRoot: "f8f6de434622433553716a8d16abf43d92ddad8fd33f0350c39f87d12e30d7e2",
				ExpectedErrorCode:       expectedErrorCode,
			},
			{
				Name:                    "proposer",
				Runner:                  notFinishRunner(testingutils.ProposerRunner(ks), testingutils.TestingProposerDutyV(gloas.DataVersionGloas)),
				Duty:                    testingutils.TestingProposerDutyV(gloas.DataVersionGloas),
				Threshold:               ks.Threshold,
				PostDutyRunnerStateRoot: "914d74606f9de8a2425b875d248532564e1770a6320f923ecad1dd12998b1158",
				ExpectedErrorCode:       types.DutyAlreadyPassedErrorCode,
			},
			{
				Name: "voluntary exit",
				Runner: notFinishTaskRunner(testingutils.VoluntaryExitRunner(ks),
					&testingutils.TestingVoluntaryExitDuty),
				Duty:                    &testingutils.TestingVoluntaryExitDuty,
				Threshold:               ks.Threshold,
				PostDutyRunnerStateRoot: "2ac409163b617c79a2a11d3919d6834d24c5c32f06113237a12afcf43e7757a0",
				ExpectedErrorCode:       expectedErrorCode,
			},
			{
				Name: "ptc attestation",
				Runner: notFinishTaskRunner(testingutils.PTCAttesterRunner(ks),
					testingutils.TestingPTCAttesterDuty()),
				Duty:                    testingutils.TestingPTCAttesterDuty(),
				Threshold:               ks.Threshold,
				PostDutyRunnerStateRoot: "2ac409163b617c79a2a11d3919d6834d24c5c32f06113237a12afcf43e7757a0",
				ExpectedErrorCode:       expectedErrorCode,
			},
		},
		ks,
	)
	for _, version := range testingutils.SupportedAggregatorVersions {

		expectedVersionedErrorCode := types.DutyAlreadyPassedErrorCode

		multiSpecTest.Tests = append(multiSpecTest.Tests, &StartNewRunnerDutySpecTest{
			Name:                    fmt.Sprintf("aggregator (%s)", version.String()),
			Runner:                  notFinishRunner(testingutils.AggregatorRunner(ks), testingutils.TestingAggregatorDuty(version)),
			Duty:                    testingutils.TestingAggregatorDuty(version),
			Threshold:               ks.Threshold,
			PostDutyRunnerStateRoot: "c47ae8ab2b504bcf0439e541f2d9d04138ccb45fee9411e12da9fd857a46a5b6",
			ExpectedErrorCode:       expectedVersionedErrorCode,
		},
		)
	}

	for _, version := range testingutils.SupportedAttestationVersions {

		expectedVersionedErrorCode := types.DutyAlreadyPassedErrorCode

		multiSpecTest.Tests = append(multiSpecTest.Tests, []*StartNewRunnerDutySpecTest{
			{
				Name:                    fmt.Sprintf("attester (%s)", version.String()),
				Runner:                  notFinishRunner(testingutils.CommitteeRunner(ks), testingutils.TestingAttesterDuty(version)),
				Duty:                    testingutils.TestingAttesterDuty(version),
				Threshold:               ks.Threshold,
				PostDutyRunnerStateRoot: "c3556c0d6524a6483057916e68c49e8815b25a47cf8e6677c5a37c2a42f89629",
				ExpectedErrorCode:       expectedVersionedErrorCode,
			},
			{
				Name:                    fmt.Sprintf("sync committee (%s)", version.String()),
				Runner:                  notFinishRunner(testingutils.CommitteeRunner(ks), testingutils.TestingSyncCommitteeDuty(version)),
				Duty:                    testingutils.TestingSyncCommitteeDuty(version),
				Threshold:               ks.Threshold,
				PostDutyRunnerStateRoot: "c3556c0d6524a6483057916e68c49e8815b25a47cf8e6677c5a37c2a42f89629",
				ExpectedErrorCode:       expectedVersionedErrorCode,
			},
			{
				Name:                    fmt.Sprintf("attester and sync committee (%s)", version.String()),
				Runner:                  notFinishRunner(testingutils.CommitteeRunner(ks), testingutils.TestingAttesterAndSyncCommitteeDuties(version)),
				Duty:                    testingutils.TestingAttesterAndSyncCommitteeDuties(version),
				Threshold:               ks.Threshold,
				PostDutyRunnerStateRoot: "c3556c0d6524a6483057916e68c49e8815b25a47cf8e6677c5a37c2a42f89629",
				ExpectedErrorCode:       expectedVersionedErrorCode,
			},
		}...)
	}

	return multiSpecTest
}
