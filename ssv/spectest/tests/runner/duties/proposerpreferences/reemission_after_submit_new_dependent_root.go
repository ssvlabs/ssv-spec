package proposerpreferences

import (
	"github.com/ssvlabs/ssv-spec/ssv"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// ReemissionAfterSubmitNewDependentRoot tests a re-emission for a slot whose preference was already submitted,
// when the dependent root has changed since (SIP #94 §5): the new preference has another signing root, so the
// prior incarnation's completion does not carry over. The re-emission signs the new preference, its peers'
// partials reach quorum, and the new preference is submitted.
func ReemissionAfterSubmitNewDependentRoot() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()

	// First incarnation: seeded as having submitted the slot's preference under an earlier dependent root.
	runner := testingutils.ProposerPreferencesRunner(ks)
	dispatcher := runner.(*ssv.ProposerPreferencesRunner)
	duty := testingutils.TestingProposerPreferencesDuty()
	firstSub := dispatcher.NewSlotRunner()
	firstSub.BaseRunner.State = ssv.NewRunnerState(ks.Threshold, duty)
	firstSub.ProposerPreferences = testingutils.TestingProposerPreferences(duty.Slot)
	firstSub.ProposerPreferences.DependentRoot = testingutils.TestingBlockRoot // not the beacon node's current one
	firstSub.BaseRunner.State.Finished = true
	dispatcher.BySlot[duty.Slot] = firstSub

	var msgs []*types.SignedSSVMessage
	for _, opID := range []types.OperatorID{1, 2, 3} {
		msgs = append(msgs, testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgProposerPreferences(nil, testingutils.PreConsensusProposerPreferencesMsg(ks.Shares[opID], opID))))
	}

	return &tests.MsgProcessingSpecTest{
		Name:          "proposer preferences reemission after submit with a new dependent root",
		Documentation: testdoc.ProposerPreferencesReemissionAfterSubmitNewDependentRootDoc,
		Runner:        runner,
		Duty:          duty, // the re-emission, under the beacon node's current dependent root
		Messages:      msgs,
		OutputMessages: []*types.PartialSignatureMessages{
			testingutils.PreConsensusProposerPreferencesMsg(ks.Shares[1], 1),
		},
		BeaconBroadcastedRoots: []string{
			testingutils.GetSSZRootNoError(testingutils.TestingSignedProposerPreferences(ks, duty.Slot)),
		},
	}
}
