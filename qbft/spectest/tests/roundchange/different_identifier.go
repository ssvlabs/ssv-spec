package roundchange

import (
	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// The tests in this file send a top-level, unprepared round change for round 2 to an instance in round 2. The
// instance identifier is testingutils.TestingIdentifier; the other identifier is a committee's
// message ID with the aggregator's role. The round change is otherwise valid.

// DifferentMsgID tests a round change whose Identifier is the instance identifier but whose SSV message MsgID
// belongs to another instance. The controller compares only the Identifier, so the instance is what refuses it.
func DifferentMsgID() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	return identifierTest(
		"round change different msg id",
		testdoc.RoundChangeDifferentMsgIDDoc,
		ks, testingutils.TestingIdentifier, testingutils.CommitteeMsgIDWithRole(ks, types.RoleAggregator),
	)
}

// DifferentIdentifier tests a round change whose Identifier and MsgID both belong to another instance
func DifferentIdentifier() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	other := testingutils.CommitteeMsgIDWithRole(ks, types.RoleAggregator)
	return identifierTest(
		"round change different identifier",
		testdoc.RoundChangeDifferentIdentifierDoc,
		ks, other, other,
	)
}

func identifierTest(name, doc string, ks *testingutils.TestKeySet, identifier, msgID []byte) tests.SpecTest {
	pre := testingutils.BaseInstance()
	pre.State.Round = 2

	inputMessages := []*types.SignedSSVMessage{
		testingutils.SignQBFTMsgWithMsgID(ks.OperatorKeys[1], types.OperatorID(1), &qbft.Message{
			MsgType:    qbft.RoundChangeMsgType,
			Height:     qbft.FirstHeight,
			Round:      2,
			Identifier: identifier,
			Root:       testingutils.TestingQBFTRootData,
			DataRound:  qbft.NoRound,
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
