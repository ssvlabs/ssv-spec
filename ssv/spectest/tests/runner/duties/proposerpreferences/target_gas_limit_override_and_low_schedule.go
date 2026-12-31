package proposerpreferences

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/ssv"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// TargetGasLimitOverrideAndLowSchedule adds two target gas limit cases to TargetGasLimit (SIP #94 §5): the
// operator's configured gas limit when the schedule holds only an entry after the proposal epoch, and a scheduled
// gas limit below the default with no operator gas limit, which is used as is. Each case runs the duty to its
// submit, and the amounts are written out.
func TargetGasLimitOverrideAndLowSchedule() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	epoch := phase0.Epoch(testingutils.TestingDutyEpochGloas)
	proposalSlot := phase0.Slot(testingutils.TestingDutySlotGloas)

	test := func(name string, gasLimit uint64, schedule []ssv.GasLimitScheduleEntry, want uint64) *tests.MsgProcessingSpecTest {
		var msgs []*types.SignedSSVMessage
		for _, opID := range []types.OperatorID{1, 2, 3} {
			msgs = append(msgs, testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgProposerPreferences(nil,
				testingutils.PreConsensusProposerPreferencesGasLimitMsg(ks.Shares[opID], opID, proposalSlot, want))))
		}
		return &tests.MsgProcessingSpecTest{
			Name:     name,
			Runner:   testingutils.ProposerPreferencesRunnerWithGasLimit(ks, gasLimit, schedule),
			Duty:     testingutils.TestingProposerPreferencesDutyForSlot(proposalSlot),
			Messages: msgs,
			OutputMessages: []*types.PartialSignatureMessages{
				testingutils.PreConsensusProposerPreferencesGasLimitMsg(ks.Shares[1], 1, proposalSlot, want),
			},
			BeaconBroadcastedRoots: []string{
				testingutils.GetSSZRootNoError(testingutils.TestingSignedProposerPreferencesWithGasLimit(ks, proposalSlot, want)),
			},
		}
	}

	return tests.NewMultiMsgProcessingSpecTest(
		"proposer preferences target gas limit override and low schedule",
		testdoc.ProposerPreferencesTargetGasLimitOverrideAndLowScheduleDoc,
		[]*tests.MsgProcessingSpecTest{
			test("operator gas limit and only an entry after the proposal epoch", 40_000_000, []ssv.GasLimitScheduleEntry{
				{Epoch: epoch + 1, GasLimit: 200_000_000},
			}, 40_000_000),
			test("scheduled gas limit below the default", 0, []ssv.GasLimitScheduleEntry{
				{Epoch: epoch, GasLimit: 30_000_000},
			}, 30_000_000),
		},
		ks,
	)
}
