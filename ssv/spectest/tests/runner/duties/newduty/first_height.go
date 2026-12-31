package newduty

import (
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// FirstHeight tests a valid start duty at slot 0
func FirstHeight() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()

	test := NewMultiStartNewRunnerDutySpecTest(
		"new duty first height",
		testdoc.NewDutyFirstHeightDoc,
		[]*StartNewRunnerDutySpecTest{
			{
				Name:      "sync committee aggregator",
				Runner:    testingutils.SyncCommitteeContributionRunner(ks),
				Duty:      &testingutils.TestingSyncCommitteeContributionDutyFirstSlot,
				Threshold: ks.Threshold,
				OutputMessages: []*types.PartialSignatureMessages{
					// The runner sends its proofs at the duty's slot, 0 here.
					func() *types.PartialSignatureMessages {
						msg := testingutils.PreConsensusCustomSlotContributionProofMsg(ks.Shares[1], ks.Shares[1], 1, 1, 0)
						msg.Slot = 0
						return msg
					}(),
					// broadcasts when starting a new duty
				},
			},
			{
				Name:      "aggregator",
				Runner:    testingutils.AggregatorRunner(ks),
				Duty:      testingutils.TestingAggregatorDutyFirstSlot(),
				Threshold: ks.Threshold,
				OutputMessages: []*types.PartialSignatureMessages{
					testingutils.PreConsensusCustomSlotSelectionProofMsg(ks.Shares[1], ks.Shares[1], 1, 1, 0),
					// broadcasts when starting a new duty
				},
			},
			{
				Name:      "proposer",
				Runner:    testingutils.ProposerRunner(ks),
				Duty:      &testingutils.TestingProposerDutyFirstSlot,
				Threshold: ks.Threshold,
				OutputMessages: []*types.PartialSignatureMessages{
					testingutils.PreConsensusRandaoMsgForSlot(ks.Shares[1], 1, testingutils.TestingProposerDutyFirstSlot.Slot),
					// broadcasts when starting a new duty
				},
			},
			{
				Name:      "attester",
				Runner:    testingutils.CommitteeRunner(ks),
				Duty:      testingutils.TestingAttesterDutyFirstSlot(),
				Threshold: ks.Threshold,
			},
			{
				Name:      "sync committee",
				Runner:    testingutils.CommitteeRunner(ks),
				Duty:      testingutils.TestingSyncCommitteeDutyFirstSlot(),
				Threshold: ks.Threshold,
			},
			{
				Name:      "attester and sync committee",
				Runner:    testingutils.CommitteeRunner(ks),
				Duty:      testingutils.TestingSyncCommitteeDutyFirstSlot(),
				Threshold: ks.Threshold,
			},
		},
		ks,
	)

	return test
}
