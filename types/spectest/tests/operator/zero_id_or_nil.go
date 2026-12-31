package operator

import (
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// ZeroIDOrNil tests an operator with ID 0 and a nil operator
func ZeroIDOrNil() *ValidationTest {
	zeroID := testingutils.TestingCommitteeMember(testingutils.Testing4SharesSet()).Committee[0]
	zeroID.OperatorID = 0

	return NewValidationTest(
		"zero id or nil",
		testdoc.OperatorValidationZeroIDOrNilDoc,
		[]*types.Operator{zeroID, nil},
		types.InvalidOperatorErrorCode,
	)
}
