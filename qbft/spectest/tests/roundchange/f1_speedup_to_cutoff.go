package roundchange

import (
	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
	"github.com/ssvlabs/ssv-spec/types/testingutils/comparable"
)

// F1SpeedupToCutoff tests an f+1 speedup from round 11 to round 12, the cutoff: the instance moves to
// round 12 and stops there without broadcasting a round change or arming a timer
func F1SpeedupToCutoff() tests.SpecTest {
	pre := testingutils.BaseInstance()
	pre.State.Round = 11
	ks := testingutils.Testing4SharesSet()

	inputMessages := []*types.SignedSSVMessage{
		testingutils.TestingRoundChangeMessageWithRound(ks.OperatorKeys[2], types.OperatorID(2), qbft.Round(12)),
		testingutils.TestingRoundChangeMessageWithRound(ks.OperatorKeys[3], types.OperatorID(3), qbft.Round(12)),
	}

	state := testingutils.BaseInstance().State
	state.Round = 12
	state.RoundChangeContainer = &qbft.MsgContainer{Msgs: map[qbft.Round][]*qbft.ProcessingMessage{
		12: {testingutils.ToProcessingMessage(inputMessages[0]), testingutils.ToProcessingMessage(inputMessages[1])},
	}}
	sc := &comparable.StateComparison{ExpectedState: state}

	test := tests.NewMsgProcessingSpecTest(
		"f+1 speed up to cutoff",
		testdoc.RoundChangeF1SpeedupToCutoffDoc,
		pre,
		sc.Root(),
		sc.ExpectedState,
		inputMessages,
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
