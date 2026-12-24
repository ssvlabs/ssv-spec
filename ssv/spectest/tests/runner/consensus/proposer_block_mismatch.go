package consensus

import (
	"crypto/rsa"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// ProposerBlockMismatch tests that the proposer runner rejects a value whose block is not the duty's (SIP #94 §4)
// on each path that runs the value check: QBFT on a proposal, and the runner on a decided value. Each value is for
// the running duty and breaks one rule only: its block is for another slot, or names another proposer.
// valcheckproposer.GloasBlocks tests the value check on its own; ValidMessage and ValidDecided are the positive
// controls of the two paths.
func ProposerBlockMismatch() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	version := gloas.DataVersionGloas
	duty := testingutils.TestingProposerDutyV(version)
	height := qbft.Height(duty.Slot)

	valueOf := func(block *gloas.BeaconBlock) []byte {
		dataSSZ, err := (&gloas.GloasProposalData{Block: block, PayloadRoot: testingutils.TestingGloasPayloadRoot}).MarshalSSZ()
		if err != nil {
			panic(err.Error())
		}
		byts, err := (&types.ValidatorConsensusData{Duty: *duty, Version: version, DataSSZ: dataSSZ}).Encode()
		if err != nil {
			panic(err.Error())
		}
		return byts
	}
	// The next slot's block; its bid is for that slot too, so the bid rules still hold.
	wrongSlotValue := valueOf(gloas.TestingBeaconBlock(duty.Slot + 1))
	wrongProposerBlock := gloas.TestingBeaconBlock(duty.Slot)
	wrongProposerBlock.ProposerIndex = duty.ValidatorIndex + 1
	wrongProposerValue := valueOf(wrongProposerBlock)

	// Operator 1 is the testing runners' leader.
	proposal := func(value []byte) *types.SignedSSVMessage {
		return testingutils.TestingProposalMessageWithIdentifierAndFullData(
			ks.OperatorKeys[1], types.OperatorID(1), testingutils.ProposerMsgID, value, height)
	}
	decided := func(value []byte) *types.SignedSSVMessage {
		return testingutils.TestingCommitMultiSignerMessageWithHeightIdentifierAndFullData(
			[]*rsa.PrivateKey{ks.OperatorKeys[1], ks.OperatorKeys[2], ks.OperatorKeys[3]},
			[]types.OperatorID{1, 2, 3},
			height,
			testingutils.ProposerMsgID,
			value,
		)
	}

	test := func(name string, consensusMsg *types.SignedSSVMessage, errCode int) *tests.MsgProcessingSpecTest {
		return &tests.MsgProcessingSpecTest{
			Name:   name,
			Runner: testingutils.ProposerRunner(ks),
			Duty:   duty,
			Messages: []*types.SignedSSVMessage{
				testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgProposer(nil, testingutils.PreConsensusRandaoMsgV(ks.Shares[1], 1, version))),
				testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgProposer(nil, testingutils.PreConsensusRandaoMsgV(ks.Shares[2], 2, version))),
				testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgProposer(nil, testingutils.PreConsensusRandaoMsgV(ks.Shares[3], 3, version))),
				consensusMsg,
			},
			// The runner's own randao share only: it signs no block.
			OutputMessages: []*types.PartialSignatureMessages{
				testingutils.PreConsensusRandaoMsgV(ks.Shares[1], 1, version),
			},
			ExpectedErrorCode: errCode,
		}
	}

	return tests.NewMultiMsgProcessingSpecTest(
		"consensus proposer block mismatch",
		testdoc.ConsensusProposerBlockMismatchDoc,
		[]*tests.MsgProcessingSpecTest{
			test("block slot does not match duty slot (proposal)",
				proposal(wrongSlotValue), types.ProposerBlockSlotMismatchErrorCode),
			test("block slot does not match duty slot (decided)",
				decided(wrongSlotValue), types.ProposerBlockSlotMismatchErrorCode),
			test("block proposer index does not match duty validator index (proposal)",
				proposal(wrongProposerValue), types.ProposerBlockProposerIndexMismatchErrorCode),
			test("block proposer index does not match duty validator index (decided)",
				decided(wrongProposerValue), types.ProposerBlockProposerIndexMismatchErrorCode),
		},
		ks,
	)
}
