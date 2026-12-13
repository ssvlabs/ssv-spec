package proposal

import (
	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
	"github.com/ssvlabs/ssv-spec/types/testingutils/comparable"
)

// FutureRoundToCutoff tests a justified proposal for round 12, the cutoff, received at round 11: the instance
// moves to round 12 and stops there without accepting the proposal, preparing or arming a timer
func FutureRoundToCutoff() tests.SpecTest {
	pre := testingutils.BaseInstance()
	pre.State.Round = 11
	ks := testingutils.Testing4SharesSet()

	rcMsgs := []*types.SignedSSVMessage{
		testingutils.TestingRoundChangeMessageWithRound(ks.OperatorKeys[1], types.OperatorID(1), 12),
		testingutils.TestingRoundChangeMessageWithRound(ks.OperatorKeys[2], types.OperatorID(2), 12),
		testingutils.TestingRoundChangeMessageWithRound(ks.OperatorKeys[3], types.OperatorID(3), 12),
	}
	proposal := testingutils.TestingProposalMessageWithParams(ks.OperatorKeys[1], types.OperatorID(1), 12, qbft.FirstHeight,
		testingutils.TestingQBFTRootData, testingutils.MarshalJustifications(rcMsgs), nil)

	state := testingutils.BaseInstance().State
	state.Round = 12
	state.ProposeContainer = &qbft.MsgContainer{Msgs: map[qbft.Round][]*qbft.ProcessingMessage{
		12: {testingutils.ToProcessingMessage(proposal)},
	}}
	sc := &comparable.StateComparison{ExpectedState: state}

	test := tests.NewMsgProcessingSpecTest(
		"proposal future round to cutoff",
		testdoc.ProposalFutureRoundToCutoffDoc,
		pre,
		sc.Root(),
		sc.ExpectedState,
		[]*types.SignedSSVMessage{proposal},
		nil,
		0,
		&testingutils.TimerState{
			Timeouts: 0,
			Round:    0,
		},
		ks,
	)

	return test
}
