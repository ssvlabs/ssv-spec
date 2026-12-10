package proposerpreferences

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/ssv"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// TargetGasLimit tests which target gas limit a preference signs (SIP #94 §5): the operator's configured gas
// limit when there is one, even if it equals the default or is below it, else the gas-limit schedule's latest
// entry at or before the proposal's epoch, else the default. Each case runs the duty to its submit, so the value
// is pinned in the operator's partial, in the quorum it joins and in the submitted preference. The amounts are
// written out, and the default is not taken from DefaultGasLimit, so that the vector pins it.
func TargetGasLimit() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	// The boundary cases propose at the last slot of epoch and at the first of the next, where boundarySchedule's
	// second entry takes effect; the others propose at TestingDutySlotGloas, in epoch.
	epoch := phase0.Epoch(testingutils.TestingDutyEpochGloas)
	nextEpochStart := types.BeaconTestNetwork.FirstSlotAtEpoch(epoch + 1)
	boundarySchedule := []ssv.GasLimitScheduleEntry{
		{Epoch: epoch, GasLimit: 100_000_000},
		{Epoch: epoch + 1, GasLimit: 200_000_000},
	}

	testAt := func(name string, proposalSlot phase0.Slot, gasLimit uint64, schedule []ssv.GasLimitScheduleEntry, want uint64) *tests.MsgProcessingSpecTest {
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
	test := func(name string, gasLimit uint64, schedule []ssv.GasLimitScheduleEntry, want uint64) *tests.MsgProcessingSpecTest {
		return testAt(name, testingutils.TestingDutySlotGloas, gasLimit, schedule, want)
	}

	return tests.NewMultiMsgProcessingSpecTest(
		"proposer preferences target gas limit",
		testdoc.ProposerPreferencesTargetGasLimitDoc,
		[]*tests.MsgProcessingSpecTest{
			test("no operator gas limit and no schedule", 0, nil, 36_000_000),
			test("entry at the proposal epoch", 0, []ssv.GasLimitScheduleEntry{
				{Epoch: epoch, GasLimit: 200_000_000},
			}, 200_000_000),
			test("entry after the proposal epoch", 0, []ssv.GasLimitScheduleEntry{
				{Epoch: epoch + 1, GasLimit: 200_000_000},
			}, 36_000_000),
			test("entry before the proposal epoch", 0, []ssv.GasLimitScheduleEntry{
				{Epoch: epoch - 1, GasLimit: 200_000_000},
			}, 200_000_000),
			test("entry at epoch zero", 0, []ssv.GasLimitScheduleEntry{
				{Epoch: 0, GasLimit: 50_000_000},
			}, 50_000_000),
			test("latest of the active entries", 0, []ssv.GasLimitScheduleEntry{
				{Epoch: epoch - 2, GasLimit: 60_000_000},
				{Epoch: epoch - 1, GasLimit: 100_000_000},
				{Epoch: epoch + 1, GasLimit: 200_000_000},
			}, 100_000_000),
			test("latest active entry below an earlier one", 0, []ssv.GasLimitScheduleEntry{
				{Epoch: epoch - 2, GasLimit: 100_000_000},
				{Epoch: epoch - 1, GasLimit: 60_000_000},
			}, 60_000_000),
			test("entries listed out of order", 0, []ssv.GasLimitScheduleEntry{
				{Epoch: epoch + 1, GasLimit: 200_000_000},
				{Epoch: epoch - 1, GasLimit: 100_000_000},
				{Epoch: epoch - 2, GasLimit: 60_000_000},
			}, 100_000_000),
			testAt("proposal at the first slot of an entry's epoch", nextEpochStart, 0, boundarySchedule, 200_000_000),
			testAt("proposal at the last slot before an entry's epoch", nextEpochStart-1, 0, boundarySchedule, 100_000_000),
			test("operator gas limit and no schedule", 45_000_000, nil, 45_000_000),
			test("operator gas limit below the scheduled one", 45_000_000, []ssv.GasLimitScheduleEntry{
				{Epoch: epoch, GasLimit: 200_000_000},
			}, 45_000_000),
			test("operator gas limit above the scheduled one", 250_000_000, []ssv.GasLimitScheduleEntry{
				{Epoch: epoch, GasLimit: 200_000_000},
			}, 250_000_000),
			test("operator gas limit equal to the default", 36_000_000, []ssv.GasLimitScheduleEntry{
				{Epoch: epoch, GasLimit: 200_000_000},
			}, 36_000_000),
			test("operator gas limit below the default", 30_000_000, []ssv.GasLimitScheduleEntry{
				{Epoch: epoch, GasLimit: 200_000_000},
			}, 30_000_000),
		},
		ks,
	)
}
