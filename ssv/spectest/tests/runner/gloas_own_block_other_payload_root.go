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

// GloasProposerOwnBlockOtherPayloadRoot tests the builder-operator test when the decided value carries this
// operator's own block with a payload root other than its own envelope's (SIP #94 §6): an operator is the builder
// operator only if its own envelope blinds to the derived one in every field, not by the block root alone. Every
// operator signs the block and the derived envelope, and the block is submitted, but this operator publishes no
// reveal.
func GloasProposerOwnBlockOtherPayloadRoot() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	slot := phase0.Slot(testingutils.TestingDutySlotGloas)
	duty := testingutils.TestingProposerDutyForSlot(slot)

	// This operator's own block (gloas.TestingBeaconBlock), with a payload root other than its own envelope's.
	proposal := testingutils.TestingGloasProposalData(slot)
	proposal.PayloadRoot = phase0.Root{0xee, 0xee}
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
		Name:          "gloas proposer own block with another payload root",
		Documentation: testdoc.GloasProposerOwnBlockOtherPayloadRootDoc,
		Runner:        testingutils.ProposerRunner(ks),
		Duty:          duty,
		Messages:      msgs,
		OutputMessages: []*types.PartialSignatureMessages{
			testingutils.PreConsensusRandaoMsgForSlot(ks.Shares[1], 1, slot),
			testingutils.PostConsensusProposerMsgFor(ks.Shares[1], 1, proposal),
		},
		// The block only: the envelope root reaches quorum too, but this operator's envelope is not the derived one.
		BeaconBroadcastedRoots: []string{
			testingutils.GetSSZRootNoError(testingutils.TestingSignedBeaconBlockOf(ks, proposal)),
		},
	}
}
