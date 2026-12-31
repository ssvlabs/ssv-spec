package roundchange

import (
	"crypto/rsa"

	"github.com/ssvlabs/ssv-spec/qbft/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// MsgIDNotIdentifier tests a round change whose SSV message MsgID belongs to another instance while its QBFT Identifier is
// the instance's. The controller compares only the Identifier.
func MsgIDNotIdentifier() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	msg := testingutils.WithMsgID([]*rsa.PrivateKey{ks.OperatorKeys[1]}, []types.OperatorID{1}, testingutils.TestingRoundChangeMessage(ks.OperatorKeys[1], 1), testingutils.TestingOtherIdentifier)
	return msgIDTest("round change msg id not identifier", testdoc.RoundChangeMsgIDNotIdentifierDoc, ks, msg)
}

// IdentifierNotMsgID tests a round change whose QBFT Identifier belongs to another instance while its SSV message MsgID is
// the instance's
func IdentifierNotMsgID() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	msg := testingutils.WithQBFTIdentifier(ks.OperatorKeys[1], 1, testingutils.TestingRoundChangeMessage(ks.OperatorKeys[1], 1), testingutils.TestingOtherIdentifier)
	return msgIDTest("round change identifier not msg id", testdoc.RoundChangeIdentifierNotMsgIDDoc, ks, msg)
}

func msgIDTest(name, doc string, ks *testingutils.TestKeySet, msg *types.SignedSSVMessage) tests.SpecTest {
	pre := testingutils.BaseInstance()
	return tests.NewMsgProcessingSpecTest(
		name,
		doc,
		pre,
		"",
		nil,
		[]*types.SignedSSVMessage{msg},
		nil,
		types.MessageIdentifierInvalidErrorCode,
		nil,
		ks,
	)
}
