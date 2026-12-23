package newduty

import (
	"fmt"

	"github.com/ssvlabs/ssv-spec/ssv"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// ConsensusNotStarted tests starting duty after prev already started but for some duties' consensus didn't start because pre-consensus didnt get quorum (different duties will enable starting a new duty)
func ConsensusNotStarted() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()

	startPreferencesRunner := func(r ssv.Runner, duty *types.ValidatorDuty) ssv.Runner {
		sub := r.(*ssv.ProposerPreferencesRunner).NewSlotRunner()
		sub.BaseRunner.State = ssv.NewRunnerState(3, duty)
		r.(*ssv.ProposerPreferencesRunner).BySlot[duty.Slot] = sub
		return r
	}
	startRunner := func(r ssv.Runner, duty types.Duty) ssv.Runner {
		r.GetBaseRunner().State = ssv.NewRunnerState(3, duty)
		return r
	}

	multiSpecTest := NewMultiStartNewRunnerDutySpecTest(
		"new duty consensus not started",
		testdoc.NewDutyConsensusNotStartedDoc,
		[]*StartNewRunnerDutySpecTest{
			{
				Name:                    "sync committee aggregator",
				Runner:                  startRunner(testingutils.SyncCommitteeContributionRunner(ks), &testingutils.TestingSyncCommitteeContributionDuty),
				Duty:                    &testingutils.TestingSyncCommitteeContributionNexEpochDuty,
				Threshold:               ks.Threshold,
				PostDutyRunnerStateRoot: "c78b42fb7db3a7683a78c2dd6a672d8d007c0997e580440c346b02d6f60f40b3",
				OutputMessages: []*types.PartialSignatureMessages{
					testingutils.PreConsensusContributionProofNextEpochMsg(ks.Shares[1], ks.Shares[1], 1, 1),
					// broadcasts when starting a new duty
				},
			},
			{
				Name:      "proposer",
				Runner:    startRunner(testingutils.ProposerRunner(ks), testingutils.TestingProposerDutyV(gloas.DataVersionGloas)),
				Duty:      testingutils.TestingProposerDutyNextEpochV(gloas.DataVersionGloas),
				Threshold: ks.Threshold,
				OutputMessages: []*types.PartialSignatureMessages{
					testingutils.PreConsensusRandaoMsgForSlot(ks.Shares[1], 1, testingutils.TestingDutySlotNextEpochV(gloas.DataVersionGloas)),
					// broadcasts when starting a new duty
				},
			},
			{
				Name:                    "voluntary exit",
				Runner:                  startRunner(testingutils.VoluntaryExitRunner(ks), &testingutils.TestingVoluntaryExitDuty),
				Duty:                    &testingutils.TestingVoluntaryExitDutyNextEpoch,
				Threshold:               ks.Threshold,
				PostDutyRunnerStateRoot: "6f6d918e15ebc7b84cb77e2d603019d1cbfb6d7293daddd48780da47c14e53ce",
				OutputMessages: []*types.PartialSignatureMessages{
					testingutils.PreConsensusVoluntaryExitNextEpochMsg(ks.Shares[1], 1), // broadcasts when starting a new duty
				},
			},
			{
				Name:      "ptc attestation",
				Runner:    startRunner(testingutils.PTCAttesterRunner(ks), testingutils.TestingPTCAttesterDuty()),
				Duty:      testingutils.TestingPTCAttesterNextEpochDuty(),
				Threshold: ks.Threshold,
				OutputMessages: []*types.PartialSignatureMessages{
					testingutils.PreConsensusPTCNextEpochMsg(ks.Shares[1], 1), // broadcasts when starting a new duty
				},
			},
			{
				// §5 state lives in the per-slot sub-runners: the still-running prior duty is seeded
				// into BySlot, and the next-epoch duty starts its own independent slot flow beside it.
				Name:      "proposer preferences",
				Runner:    startPreferencesRunner(testingutils.ProposerPreferencesRunner(ks), testingutils.TestingProposerPreferencesDuty()),
				Duty:      testingutils.TestingProposerPreferencesNextEpochDuty(),
				Threshold: ks.Threshold,
				OutputMessages: []*types.PartialSignatureMessages{
					testingutils.PreConsensusProposerPreferencesNextEpochMsg(ks.Shares[1], 1), // broadcasts when starting a new duty
				},
			},
		},
		ks,
	)

	for _, version := range testingutils.SupportedAggregatorVersions {
		multiSpecTest.Tests = append(multiSpecTest.Tests, &StartNewRunnerDutySpecTest{
			Name:                    fmt.Sprintf("aggregator (%s)", version.String()),
			Runner:                  startRunner(testingutils.AggregatorRunner(ks), testingutils.TestingAggregatorDuty(version)),
			Duty:                    testingutils.TestingAggregatorDutyNextEpoch(version),
			Threshold:               ks.Threshold,
			PostDutyRunnerStateRoot: "f5fd1090974190cecfecd5ffbc1f55f8b17c9c1b8f6c4e2888412517c8fb8e73",
			OutputMessages: []*types.PartialSignatureMessages{
				testingutils.PreConsensusSelectionProofNextEpochMsg(ks.Shares[1], ks.Shares[1], 1, 1, version),
				// broadcasts when starting a new duty
			},
		})
	}

	for _, version := range testingutils.SupportedAttestationVersions {
		multiSpecTest.Tests = append(multiSpecTest.Tests, []*StartNewRunnerDutySpecTest{
			{
				Name:                    fmt.Sprintf("attester (%s)", version.String()),
				Runner:                  startRunner(testingutils.CommitteeRunner(ks), testingutils.TestingAttesterDuty(version)),
				Duty:                    testingutils.TestingAttesterDutyNextEpoch(version),
				Threshold:               ks.Threshold,
				PostDutyRunnerStateRoot: "198b4b184304c99c41b4c161bf33c1427a727f520ef946e29f4880c11646b1a3",
			},
			{
				Name:                    fmt.Sprintf("sync committee (%s)", version.String()),
				Runner:                  startRunner(testingutils.CommitteeRunner(ks), testingutils.TestingSyncCommitteeDuty(version)),
				Duty:                    testingutils.TestingSyncCommitteeDutyNextEpoch(version),
				Threshold:               ks.Threshold,
				PostDutyRunnerStateRoot: "198b4b184304c99c41b4c161bf33c1427a727f520ef946e29f4880c11646b1a3",
			},
			{
				Name:                    fmt.Sprintf("attester and sync committee (%s)", version.String()),
				Runner:                  startRunner(testingutils.CommitteeRunner(ks), testingutils.TestingAttesterAndSyncCommitteeDuties(version)),
				Duty:                    testingutils.TestingAttesterAndSyncCommitteeDutiesNextEpoch(version),
				Threshold:               ks.Threshold,
				PostDutyRunnerStateRoot: "198b4b184304c99c41b4c161bf33c1427a727f520ef946e29f4880c11646b1a3",
			},
		}...)
	}

	return multiSpecTest
}
