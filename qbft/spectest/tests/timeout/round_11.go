package timeout

import (
	"github.com/ssvlabs/ssv-spec/qbft/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
	"github.com/ssvlabs/ssv-spec/types/testingutils/comparable"
)

// Round11 tests calling UponRoundTimeout for round 11, the last round below CutoffRound: the instance
// moves to round 12, the cutoff, and stops there without broadcasting a round change or arming a timer
func Round11() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	sc := round11StateComparison()

	pre := testingutils.BaseInstance()
	pre.State.Round = 11
	pre.State.ProposalAcceptedForCurrentRound = testingutils.ToProcessingMessage(testingutils.TestingProposalMessageWithRound(ks.OperatorKeys[1], types.OperatorID(1), 11))

	test := NewSpecTest(
		"round 11",
		testdoc.TimeoutRound11Doc,
		pre,
		sc.Root(),
		sc.ExpectedState,
		nil,
		&testingutils.TimerState{
			Timeouts: 0,
			Round:    0,
		},
		0,
		ks,
	)

	return test
}

func round11StateComparison() *comparable.StateComparison {
	state := testingutils.BaseInstance().State
	state.Round = 12

	return &comparable.StateComparison{ExpectedState: state}
}
