package operator

import (
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// Valid tests a valid operator
func Valid() *ValidationTest {
	operator := testingutils.TestingCommitteeMember(testingutils.Testing4SharesSet()).Committee[0]

	return NewValidationTest(
		"valid",
		testdoc.OperatorValidationValidDoc,
		[]*types.Operator{operator},
		0,
	)
}
