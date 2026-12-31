package roundchange

import (
	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// The tests in this file run an instance whose identifier is the committee's COMMITTEE message ID. The other
// identifier is the same committee's message ID with the aggregator's role, which differs in the role alone. The
// DifferentDutyExecutor and DifferentDomain tests use the instance identifier with only its duty executor ID or only
// its domain changed, so that every part of the identifier is compared. Prepares with the other identifier are
// otherwise valid: same height, round, root and signers, with valid signatures.

// JustificationDifferentIdentifier tests a prepared round change whose prepare justifications have another
// instance's Identifier and MsgID
func JustificationDifferentIdentifier() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	own, other := testingutils.CommitteeMsgID(ks), testingutils.CommitteeMsgIDWithRole(ks, types.RoleAggregator)

	return justificationIdentifierTest(
		"justification different identifier",
		testdoc.RoundChangeJustificationDifferentIdentifierDoc,
		ks, own, other, other,
	)
}

// JustificationDifferentMsgID tests a prepared round change whose prepare justifications have the instance
// identifier as Identifier but another instance's identifier as MsgID
func JustificationDifferentMsgID() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	own, other := testingutils.CommitteeMsgID(ks), testingutils.CommitteeMsgIDWithRole(ks, types.RoleAggregator)

	return justificationIdentifierTest(
		"justification different msg id",
		testdoc.RoundChangeJustificationDifferentMsgIDDoc,
		ks, own, own, other,
	)
}

// JustificationDifferentQBFTIdentifier tests a prepared round change whose prepare justifications have the instance
// identifier as MsgID but another instance's identifier as Identifier
func JustificationDifferentQBFTIdentifier() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	own, other := testingutils.CommitteeMsgID(ks), testingutils.CommitteeMsgIDWithRole(ks, types.RoleAggregator)

	return justificationIdentifierTest(
		"justification different qbft identifier",
		testdoc.RoundChangeJustificationDifferentQBFTIdentifierDoc,
		ks, own, other, own,
	)
}

// JustificationSecondDifferentIdentifier tests a prepared round change of whose prepare justifications only the
// second has another instance's Identifier and MsgID. The first and the last are valid, so the round change is
// refused only if every prepare justification is checked.
func JustificationSecondDifferentIdentifier() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	own, other := testingutils.CommitteeMsgID(ks), testingutils.CommitteeMsgIDWithRole(ks, types.RoleAggregator)

	prepares := justificationPrepares(ks, own, own)
	prepares[1] = justificationPrepares(ks, other, other)[1]

	return justificationPreparesTest(
		"justification second different identifier",
		testdoc.RoundChangeJustificationSecondDifferentIdentifierDoc,
		ks, own, prepares,
	)
}

// JustificationDifferentDutyExecutor tests a prepared round change whose prepare justifications have the instance's
// domain and role but another duty executor ID
func JustificationDifferentDutyExecutor() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	own := testingutils.CommitteeMsgID(ks)

	other := types.MessageID(own)
	other[len(other)-1] ^= 0xff // the duty executor ID's last byte, which is the committee ID's

	return justificationIdentifierTest(
		"justification different duty executor",
		testdoc.RoundChangeJustificationDifferentDutyExecutorDoc,
		ks, own, other[:], other[:],
	)
}

// JustificationDifferentDomain tests a prepared round change whose prepare justifications have the instance's role
// and duty executor ID but another domain
func JustificationDifferentDomain() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	own := testingutils.CommitteeMsgID(ks)

	other := types.MessageID(own)
	other[0] ^= 0xff // the domain's first byte

	return justificationIdentifierTest(
		"justification different domain",
		testdoc.RoundChangeJustificationDifferentDomainDoc,
		ks, own, other[:], other[:],
	)
}

// justificationPrepares returns a quorum of round 1 prepares with the given Identifier and MsgID
func justificationPrepares(ks *testingutils.TestKeySet, identifier, msgID []byte) []*types.SignedSSVMessage {
	prepares := make([]*types.SignedSSVMessage, 0, 3)
	for _, id := range []types.OperatorID{1, 2, 3} {
		prepares = append(prepares, testingutils.SignQBFTMsgWithMsgID(ks.OperatorKeys[id], id, &qbft.Message{
			MsgType:    qbft.PrepareMsgType,
			Height:     qbft.FirstHeight,
			Round:      qbft.FirstRound,
			Identifier: identifier,
			Root:       testingutils.TestingQBFTRootData,
		}, msgID))
	}
	return prepares
}

// justificationIdentifierTest processes a round 2 round change with the instance identifier own, prepared in round 1
// and justified by a quorum of prepares with the given Identifier and MsgID
func justificationIdentifierTest(name, doc string, ks *testingutils.TestKeySet, own, identifier, msgID []byte) tests.SpecTest {
	return justificationPreparesTest(name, doc, ks, own, justificationPrepares(ks, identifier, msgID))
}

// justificationPreparesTest processes a round 2 round change with the instance identifier own, prepared in round 1
// and justified by prepares
func justificationPreparesTest(name, doc string, ks *testingutils.TestKeySet, own []byte, prepares []*types.SignedSSVMessage) tests.SpecTest {
	pre := testingutils.BaseInstance()
	pre.State.ID = own
	pre.State.Round = 2

	rc := testingutils.SignQBFTMsg(ks.OperatorKeys[1], types.OperatorID(1), &qbft.Message{
		MsgType:                  qbft.RoundChangeMsgType,
		Height:                   qbft.FirstHeight,
		Round:                    2,
		Identifier:               own,
		Root:                     testingutils.TestingQBFTRootData,
		DataRound:                qbft.FirstRound,
		RoundChangeJustification: testingutils.MarshalJustifications(prepares),
	})
	rc.FullData = testingutils.TestingQBFTFullData

	return tests.NewMsgProcessingSpecTest(
		name,
		doc,
		pre,
		"",
		nil,
		[]*types.SignedSSVMessage{rc},
		nil,
		types.MessageIdentifierInvalidErrorCode,
		nil,
		ks,
	)
}
