package roundchange

import (
	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
	"github.com/ssvlabs/ssv-spec/types/testingutils/comparable"
)

// LeaderJumpFutureRound tests a round-change quorum for round 11 completing while the instance is at round 10
// and leads round 11: the leader moves to round 11 before proposing, so its proposal is for round 11 and is
// justified by the round-11 quorum
func LeaderJumpFutureRound() tests.SpecTest {
	pre := testingutils.BaseInstance()
	pre.State.Round = 9
	ks := testingutils.Testing4SharesSet()

	rcLow2 := testingutils.TestingRoundChangeMessageWithRound(ks.OperatorKeys[2], types.OperatorID(2), qbft.Round(10))
	rcHigh := []*types.SignedSSVMessage{
		testingutils.TestingRoundChangeMessageWithRound(ks.OperatorKeys[2], types.OperatorID(2), qbft.Round(11)),
		testingutils.TestingRoundChangeMessageWithRound(ks.OperatorKeys[3], types.OperatorID(3), qbft.Round(11)),
		testingutils.TestingRoundChangeMessageWithRound(ks.OperatorKeys[4], types.OperatorID(4), qbft.Round(11)),
	}
	// RC(10) and RC(11) from operator 2 and RC(11) from operator 3 make an f+1 speedup to round 10, the
	// lowest of those rounds. RC(11) from operator 4 then completes the round-11 quorum, whose leader is this operator
	inputMessages := append([]*types.SignedSSVMessage{rcLow2}, rcHigh...)

	outputMessages := []*types.SignedSSVMessage{
		testingutils.TestingRoundChangeMessageWithParams(ks.OperatorKeys[1], types.OperatorID(1), 10, qbft.FirstHeight,
			[32]byte{}, 0, [][]byte{}),
		testingutils.TestingProposalMessageWithParams(ks.OperatorKeys[1], types.OperatorID(1), 11, qbft.FirstHeight,
			testingutils.TestingQBFTRootData, testingutils.MarshalJustifications(rcHigh), nil),
	}

	state := testingutils.BaseInstance().State
	state.Round = 11
	state.RoundChangeContainer = &qbft.MsgContainer{Msgs: map[qbft.Round][]*qbft.ProcessingMessage{
		10: {testingutils.ToProcessingMessage(rcLow2)},
		11: {
			testingutils.ToProcessingMessage(rcHigh[0]),
			testingutils.ToProcessingMessage(rcHigh[1]),
			testingutils.ToProcessingMessage(rcHigh[2]),
		},
	}}
	sc := &comparable.StateComparison{ExpectedState: state}

	test := tests.NewMsgProcessingSpecTest(
		"leader jump to future round",
		testdoc.RoundChangeLeaderJumpFutureRoundDoc,
		pre,
		sc.Root(),
		sc.ExpectedState,
		inputMessages,
		outputMessages,
		0,
		&testingutils.TimerState{
			Timeouts: 2,
			Round:    qbft.Round(11),
		},
		ks,
	)

	return test
}
