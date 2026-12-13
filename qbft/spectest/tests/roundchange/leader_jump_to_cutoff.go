package roundchange

import (
	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
	"github.com/ssvlabs/ssv-spec/types/testingutils/comparable"
)

// LeaderJumpToCutoff tests a round-change quorum for round 12, the cutoff, completing while the instance
// is at round 11 and leads round 12: the leader moves to round 12 and stops there without proposing
func LeaderJumpToCutoff() tests.SpecTest {
	pre := testingutils.BaseInstance()
	pre.State.Round = 10
	ks := testingutils.Testing4SharesSet()

	rcLow2 := testingutils.TestingRoundChangeMessageWithRound(ks.OperatorKeys[2], types.OperatorID(2), qbft.Round(11))
	rcHigh := []*types.SignedSSVMessage{
		testingutils.TestingRoundChangeMessageWithRound(ks.OperatorKeys[2], types.OperatorID(2), qbft.Round(12)),
		testingutils.TestingRoundChangeMessageWithRound(ks.OperatorKeys[3], types.OperatorID(3), qbft.Round(12)),
		testingutils.TestingRoundChangeMessageWithRound(ks.OperatorKeys[4], types.OperatorID(4), qbft.Round(12)),
	}
	// RC(11) and RC(12) from operator 2 and RC(12) from operator 3 make an f+1 speedup to round 11, the
	// lowest of those rounds. RC(12) from operator 4 then completes the round-12 quorum, whose leader is this operator
	inputMessages := append([]*types.SignedSSVMessage{rcLow2}, rcHigh...)

	outputMessages := []*types.SignedSSVMessage{
		testingutils.TestingRoundChangeMessageWithParams(ks.OperatorKeys[1], types.OperatorID(1), 11, qbft.FirstHeight,
			[32]byte{}, 0, [][]byte{}),
	}

	state := testingutils.BaseInstance().State
	state.Round = 12
	state.RoundChangeContainer = &qbft.MsgContainer{Msgs: map[qbft.Round][]*qbft.ProcessingMessage{
		11: {testingutils.ToProcessingMessage(rcLow2)},
		12: {
			testingutils.ToProcessingMessage(rcHigh[0]),
			testingutils.ToProcessingMessage(rcHigh[1]),
			testingutils.ToProcessingMessage(rcHigh[2]),
		},
	}}
	sc := &comparable.StateComparison{ExpectedState: state}

	test := tests.NewMsgProcessingSpecTest(
		"leader jump to cutoff",
		testdoc.RoundChangeLeaderJumpToCutoffDoc,
		pre,
		sc.Root(),
		sc.ExpectedState,
		inputMessages,
		outputMessages,
		0,
		&testingutils.TimerState{
			Timeouts: 1,
			Round:    qbft.Round(11),
		},
		ks,
	)

	return test
}
