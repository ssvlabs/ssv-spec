package runner

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// GloasProposerEnvelopeExecutionRequestsRoot tests where the envelope's execution_requests_root comes from (SIP #94
// §6): the bid's execution_requests_root, which commits to this slot's payload requests, and not the root of the
// block's parent_execution_requests. The decided self-build block carries a withdrawal request in its parent
// execution requests while its bid commits to empty requests, so the two roots differ. Every operator signs the
// block and the envelope with the bid's root, and the block is submitted; this operator's own produce is another
// block, so it publishes no reveal.
func GloasProposerEnvelopeExecutionRequestsRoot() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	slot := phase0.Slot(testingutils.TestingDutySlotGloas)
	duty := testingutils.TestingProposerDutyForSlot(slot)

	proposal := &gloas.GloasProposalData{
		Block:       gloas.TestingBeaconBlockWithLists(slot, gloas.TestingBlockLists{WithdrawalRequests: 1}),
		PayloadRoot: testingutils.TestingGloasPayloadRoot,
	}
	// The vector's premise: the two candidate roots differ.
	parentRequestsRoot, err := proposal.Block.Body.ParentExecutionRequests.HashTreeRoot()
	if err != nil {
		panic(err.Error())
	}
	if parentRequestsRoot == proposal.Block.Body.SignedExecutionPayloadBid.Message.ExecutionRequestsRoot {
		panic("bid and parent execution requests roots must differ")
	}
	dataSSZ, err := proposal.MarshalSSZ()
	if err != nil {
		panic(err.Error())
	}
	cd := &types.ValidatorConsensusData{Duty: *duty, Version: gloas.DataVersionGloas, DataSSZ: dataSSZ}

	var msgs []*types.SignedSSVMessage
	for _, opID := range []types.OperatorID{1, 2, 3} {
		msgs = append(msgs, testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgProposer(nil, testingutils.PreConsensusRandaoMsgForSlot(ks.Shares[opID], opID, slot))))
	}
	msgs = append(msgs, testingutils.SSVDecidingMsgsForHeight(cd, testingutils.ProposerMsgID, qbft.Height(slot), ks)...)
	for _, opID := range []types.OperatorID{1, 2, 3} {
		msgs = append(msgs, testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgProposer(nil, testingutils.PostConsensusProposerMsgFor(ks.Shares[opID], opID, proposal))))
	}

	return &tests.MsgProcessingSpecTest{
		Name:          "gloas proposer envelope execution requests root",
		Documentation: testdoc.GloasProposerEnvelopeExecutionRequestsRootDoc,
		Runner:        testingutils.ProposerRunner(ks),
		Duty:          duty,
		Messages:      msgs,
		OutputMessages: []*types.PartialSignatureMessages{
			testingutils.PreConsensusRandaoMsgForSlot(ks.Shares[1], 1, slot),
			testingutils.PostConsensusProposerMsgFor(ks.Shares[1], 1, proposal),
		},
		BeaconBroadcastedRoots: []string{
			testingutils.GetSSZRootNoError(testingutils.TestingSignedBeaconBlockOf(ks, proposal)),
		},
	}
}
