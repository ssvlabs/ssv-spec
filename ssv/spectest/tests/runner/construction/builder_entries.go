package runnerconstruction

import (
	"fmt"

	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/ssv"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// builderEntries returns n builder entries with distinct auth data.
func builderEntries(n int) []ssv.BuilderEntry {
	entries := make([]ssv.BuilderEntry, 0, n)
	for i := 0; i < n; i++ {
		entries = append(entries, ssv.BuilderEntry{Data: []byte(fmt.Sprintf("builder-auth-data-%02d", i))})
	}
	return entries
}

// oneShare is the share map of a single validator.
func oneShare() map[phase0.ValidatorIndex]*types.Share {
	return testingutils.ShareMapFromKeySetMap(map[phase0.ValidatorIndex]*testingutils.TestKeySet{
		testingutils.TestingValidatorIndex: testingutils.Testing4SharesSet(),
	})
}

// BuilderEntriesAtCap tests that a proposer-preferences runner is built with as many builder entries as SSV's
// cap allows (SIP #94 §5). The count is written out, and not taken from MaxBuilderEntries, so that the vector
// pins it.
func BuilderEntriesAtCap() tests.SpecTest {
	return &RunnerConstructionSpecTest{
		Name:           "builder entries at cap",
		Type:           testdoc.RunnerConstructionSpecTestType,
		Documentation:  testdoc.RunnerConstructionBuilderEntriesAtCapDoc,
		Shares:         oneShare(),
		BuilderEntries: builderEntries(8),
		RoleError:      map[types.RunnerRole]string{types.RoleProposerPreferences: ""},
	}
}

// BuilderEntriesOverCap tests that a proposer-preferences runner is not built with more builder entries than
// SSV's cap (SIP #94 §5). The cap counts configured entries, those sharing auth data included: here nine entries
// carry eight distinct auth data, which a cap on distinct data would let through.
func BuilderEntriesOverCap() tests.SpecTest {
	entries := builderEntries(8)
	entries = append(entries, ssv.BuilderEntry{Data: entries[0].Data, URL: "https://builder-mirror.example"})

	return &RunnerConstructionSpecTest{
		Name:           "builder entries over cap",
		Type:           testdoc.RunnerConstructionSpecTestType,
		Documentation:  testdoc.RunnerConstructionBuilderEntriesOverCapDoc,
		Shares:         oneShare(),
		BuilderEntries: entries,
		RoleErrorCode: map[types.RunnerRole]int{
			types.RoleProposerPreferences: types.ProposerPreferencesTooManyBuilderEntriesErrorCode,
		},
	}
}
