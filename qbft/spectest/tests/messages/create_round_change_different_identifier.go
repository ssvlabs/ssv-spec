package messages

import (
	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// CreateRoundChangeDifferentIdentifier tests creating a round change msg that was previously prepared, when the
// prepare container holds a quorum of prepares whose Identifier and MsgID belong to another instance (shouldn't
// happen: prepares are checked against the instance identifier before they enter the container). They are
// otherwise valid for the prepared round and value.
// None of them may be used as a justification, so the result should be an unjustified round change.
func CreateRoundChangeDifferentIdentifier() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	other := testingutils.CommitteeMsgIDWithRole(ks, types.RoleAggregator)
	prepareJustifications := make([]*types.SignedSSVMessage, 0, 3)
	for _, id := range []types.OperatorID{1, 2, 3} {
		prepareJustifications = append(prepareJustifications,
			testingutils.TestingPrepareMessageWithParams(ks.OperatorKeys[id], id, qbft.FirstRound, qbft.FirstHeight, other, testingutils.TestingQBFTRootData))
	}
	sc := CreateRoundChangeNoJustificationQuorumSC()
	test := tests.NewCreateMsgSpecTest(
		"create round change different identifier",
		testdoc.MessagesCreateRoundChangeDifferentIdentifierDoc,
		testingutils.TestingQBFTRootData,
		testingutils.TestingQBFTFullData,
		qbft.FirstRound,
		nil,
		prepareJustifications,
		tests.CreateRoundChange,
		sc.Root(),
		sc.ExpectedState,
		0,
		ks,
	)

	return test
}
