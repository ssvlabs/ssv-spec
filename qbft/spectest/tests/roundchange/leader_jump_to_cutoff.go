package roundchange

import (
	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// LeaderJumpToCutoff tests a round-change quorum for round 12, the cutoff, completing while the instance
// is at round 11 and leads round 12. A stray RC(11) made the earlier f+1 speedup stop at round 11. The
// leader moves to round 12 and stops there without proposing
func LeaderJumpToCutoff() tests.SpecTest {
	pre := testingutils.BaseInstance()
	pre.State.Round = 10
	ks := testingutils.Testing4SharesSet()

	inputMessages := []*types.SignedSSVMessage{
		testingutils.TestingRoundChangeMessageWithRound(ks.OperatorKeys[2], types.OperatorID(2), qbft.Round(11)),
		testingutils.TestingRoundChangeMessageWithRound(ks.OperatorKeys[2], types.OperatorID(2), qbft.Round(12)),
		// f+1 speedup to round 11, the lowest round among the two signers' future round changes
		testingutils.TestingRoundChangeMessageWithRound(ks.OperatorKeys[3], types.OperatorID(3), qbft.Round(12)),
		// completes the round-12 quorum, with this operator as round 12's leader
		testingutils.TestingRoundChangeMessageWithRound(ks.OperatorKeys[4], types.OperatorID(4), qbft.Round(12)),
	}

	outputMessages := []*types.SignedSSVMessage{
		testingutils.TestingRoundChangeMessageWithParams(ks.OperatorKeys[1], types.OperatorID(1), 11, qbft.FirstHeight,
			[32]byte{}, 0, [][]byte{}),
	}

	test := tests.NewMsgProcessingSpecTest(
		"leader jump to cutoff",
		testdoc.RoundChangeLeaderJumpToCutoffDoc,
		pre,
		"",
		nil,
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
