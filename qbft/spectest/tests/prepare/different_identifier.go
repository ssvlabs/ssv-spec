package prepare

import (
	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// The tests in this file send a top-level prepare to an instance that accepted a proposal for the round. The
// instance identifier is testingutils.TestingIdentifier; the other identifier is a committee's message ID
// with the aggregator's role. The prepare is otherwise valid: same height, round and root, signed by a committee member.

// DifferentMsgID tests a prepare whose Identifier is the instance identifier but whose SSV message MsgID belongs to
// another instance. The controller compares only the Identifier, so the instance is what refuses it.
func DifferentMsgID() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	return identifierTest(
		"prepare different msg id",
		testdoc.PrepareDifferentMsgIDDoc,
		ks, testingutils.TestingIdentifier, testingutils.CommitteeMsgIDWithRole(ks, types.RoleAggregator),
	)
}

// DifferentIdentifier tests a prepare whose Identifier and MsgID both belong to another instance
func DifferentIdentifier() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	other := testingutils.CommitteeMsgIDWithRole(ks, types.RoleAggregator)
	return identifierTest(
		"prepare different identifier",
		testdoc.PrepareDifferentIdentifierDoc,
		ks, other, other,
	)
}

func identifierTest(name, doc string, ks *testingutils.TestKeySet, identifier, msgID []byte) tests.SpecTest {
	pre := testingutils.BaseInstance()
	pre.State.ProposalAcceptedForCurrentRound = testingutils.ToProcessingMessage(testingutils.TestingProposalMessage(ks.OperatorKeys[1], types.OperatorID(1)))

	inputMessages := []*types.SignedSSVMessage{
		testingutils.SignQBFTMsgWithMsgID(ks.OperatorKeys[1], types.OperatorID(1), &qbft.Message{
			MsgType:    qbft.PrepareMsgType,
			Height:     qbft.FirstHeight,
			Round:      qbft.FirstRound,
			Identifier: identifier,
			Root:       testingutils.TestingQBFTRootData,
		}, msgID),
	}

	return tests.NewMsgProcessingSpecTest(
		name,
		doc,
		pre,
		"",
		nil,
		inputMessages,
		nil,
		types.MessageIdentifierInvalidErrorCode,
		nil,
		ks,
	)
}
