package proposerpreferences

import (
	"fmt"

	"github.com/ssvlabs/ssv-spec/ssv"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// BuilderRequestAuthCapAtMax tests a configuration at SSV's cap on builder entries (SIP #94 §5): with
// MaxBuilderEntries distinct entries, the round freezes every one and broadcasts their partials in a single
// container, the largest it sends. The assertion is the broadcast itself: no peer partials are fed, so no root
// reaches quorum. More entries than the cap do not build a runner (runnerconstruction.BuilderEntriesOverCap).
func BuilderRequestAuthCapAtMax() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()

	entries := make([]ssv.BuilderEntry, 0, ssv.MaxBuilderEntries)
	frozenData := make([][]byte, 0, ssv.MaxBuilderEntries)
	for i := 0; i < ssv.MaxBuilderEntries; i++ {
		data := []byte(fmt.Sprintf("cap-builder-auth-data-%02d", i))
		entries = append(entries, ssv.BuilderEntry{Data: data})
		frozenData = append(frozenData, data)
	}

	runner := testingutils.ProposerPreferencesRunner(ks)
	runner.(*ssv.ProposerPreferencesRunner).BuilderEntries = entries

	return &tests.MsgProcessingSpecTest{
		Name:          "proposer preferences builder request auth cap at max",
		Documentation: testdoc.ProposerPreferencesBuilderRequestAuthCapAtMaxDoc,
		Runner:        runner,
		Duty:          testingutils.TestingProposerPreferencesDuty(),
		Messages:      []*types.SignedSSVMessage{},
		OutputMessages: []*types.PartialSignatureMessages{
			testingutils.PreConsensusProposerPreferencesMsg(ks.Shares[1], 1),            // preference partial, broadcast when starting a new duty
			testingutils.PreConsensusBuilderRequestAuthMsg(ks.Shares[1], 1, frozenData), // exactly MaxBuilderEntries auth partials
		},
		BeaconBroadcastedRoots: []string{},
	}
}
