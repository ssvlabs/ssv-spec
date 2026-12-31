package decided

import (
	"crypto/rsa"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// MsgIDNotIdentifier tests a decided msg whose SSV message MsgID belongs to another instance while its QBFT
// Identifier is the controller's. The decided path wraps the message validation error in CommitMessageInvalidErrorCode.
func MsgIDNotIdentifier() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	sks := []*rsa.PrivateKey{ks.OperatorKeys[1], ks.OperatorKeys[2], ks.OperatorKeys[3]}
	ids := []types.OperatorID{1, 2, 3}
	msg := testingutils.WithMsgID(sks, ids,
		testingutils.TestingCommitMultiSignerMessageWithHeight(sks, ids, qbft.FirstHeight),
		testingutils.TestingOtherIdentifier)

	return tests.NewControllerSpecTest(
		"decide msg id not identifier",
		testdoc.ControllerDecidedMsgIDNotIdentifierDoc,
		[]*tests.RunInstanceData{
			{
				InputValue:    testingutils.TestingQBFTFullData,
				InputMessages: []*types.SignedSSVMessage{msg},
			},
		},
		nil,
		types.CommitMessageInvalidErrorCode,
		nil,
		ks,
	)
}
