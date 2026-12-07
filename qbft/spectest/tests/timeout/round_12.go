package timeout

import (
	"github.com/ssvlabs/ssv-spec/qbft/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
	"github.com/ssvlabs/ssv-spec/types/testingutils/comparable"
)

// Round12 tests calling UponRoundTimeout for round 12 (CutoffRound): the instance stops processing
// timeouts, so nothing is broadcast and no timer is armed
func Round12() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	sc := round12StateComparison()

	pre := testingutils.BaseInstance()
	pre.State.Round = 12
	pre.State.ProposalAcceptedForCurrentRound = testingutils.ToProcessingMessage(testingutils.TestingProposalMessageWithRound(ks.OperatorKeys[1],
		types.OperatorID(1), 12))

	test := NewSpecTest(
		"round 12",
		testdoc.TimeoutRound12Doc,
		pre,
		sc.Root(),
		sc.ExpectedState,
		nil,
		&testingutils.TimerState{
			Timeouts: 0,
			Round:    0,
		},
		types.TimeoutInstanceErrorCode,
		ks,
	)

	return test
}

func round12StateComparison() *comparable.StateComparison {
	ks := testingutils.Testing4SharesSet()
	state := testingutils.BaseInstance().State
	state.Round = 12
	state.ProposalAcceptedForCurrentRound = testingutils.ToProcessingMessage(testingutils.TestingProposalMessageWithRound(ks.OperatorKeys[1],
		types.OperatorID(1), 12))

	return &comparable.StateComparison{ExpectedState: state}
}
