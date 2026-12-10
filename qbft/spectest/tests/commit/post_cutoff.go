package commit

import (
	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/qbft/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// PostCutoff tests processing a commit msg when round >= cutoff
func PostCutoff() tests.SpecTest {
	return cutoffTest("round cutoff commit message", testdoc.CommitTestPostCutoffDoc, 15)
}

// AtCutoff tests processing a commit msg when round == cutoff (12), the first round that stops processing
func AtCutoff() tests.SpecTest {
	return cutoffTest("at cutoff commit message", testdoc.CommitTestAtCutoffDoc, 12)
}

func cutoffTest(name, doc string, round qbft.Round) tests.SpecTest {
	ks := testingutils.Testing4SharesSet()

	pre := testingutils.BaseInstance()
	pre.State.Round = round

	msgs := []*types.SignedSSVMessage{
		testingutils.TestingCommitMessageWithRound(ks.OperatorKeys[1], types.OperatorID(1), round),
	}

	test := tests.NewMsgProcessingSpecTest(
		name,
		doc,
		pre,
		"",
		nil,
		msgs,
		nil,
		types.InstanceStoppedProcessingMessagesErrorCode,
		nil,
		ks,
	)

	return test
}
