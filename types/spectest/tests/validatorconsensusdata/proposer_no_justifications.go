package validatorconsensusdata

import (
	"github.com/ssvlabs/ssv-spec/types/gloas"

	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// ProposerNoJustifications tests an invalid consensus data with no proposer justifications
func ProposerNoJustifications() *ValidatorConsensusDataTest {

	// To-do: add error when pre-consensus justification check is added.

	cd := testingutils.TestProposerConsensusDataV(gloas.DataVersionGloas)

	return NewValidatorConsensusDataTest(
		"proposer no justification",
		testdoc.ValidatorConsensusDataTestProposerNoJustificationsDoc,
		*cd,
		0,
	)
}
