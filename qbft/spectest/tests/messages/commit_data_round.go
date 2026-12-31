package messages

import (
	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// CommitWithDataRound tests a commit message that carries its own round as a prepared round
func CommitWithDataRound() tests.SpecTest {
	return withDataRound(qbft.CommitMsgType, qbft.FirstRound, "commit with data round",
		testdoc.MessagesCommitWithDataRoundDoc, types.MessageRoundInvalidErrorCode)
}

// CommitWithOtherDataRound tests a commit message that carries a prepared round other than its own round
func CommitWithOtherDataRound() tests.SpecTest {
	return withDataRound(qbft.CommitMsgType, 2, "commit with other data round",
		testdoc.MessagesCommitWithOtherDataRoundDoc, types.MessageRoundInvalidErrorCode)
}

// PrepareWithDataRound tests a prepare message that carries a prepared round. Only a commit must not carry one.
func PrepareWithDataRound() tests.SpecTest {
	return withDataRound(qbft.PrepareMsgType, qbft.FirstRound, "prepare with data round",
		testdoc.MessagesPrepareWithDataRoundDoc, 0)
}

// ProposalWithDataRound tests a proposal message that carries a prepared round. Only a commit must not carry one.
func ProposalWithDataRound() tests.SpecTest {
	return withDataRound(qbft.ProposalMsgType, qbft.FirstRound, "proposal with data round",
		testdoc.MessagesProposalWithDataRoundDoc, 0)
}

func withDataRound(msgType qbft.MessageType, dataRound qbft.Round, name, doc string, expectedErrorCode int) tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	msg := testingutils.SignQBFTMsg(ks.OperatorKeys[1], types.OperatorID(1), &qbft.Message{
		MsgType:    msgType,
		Height:     qbft.FirstHeight,
		Round:      qbft.FirstRound,
		Identifier: testingutils.TestingIdentifier,
		Root:       testingutils.TestingQBFTRootData,
		DataRound:  dataRound,
	})

	return tests.NewMsgSpecTest(name, doc, []*types.SignedSSVMessage{msg}, nil, nil, expectedErrorCode, ks)
}
