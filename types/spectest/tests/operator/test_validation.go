package operator

import (
	reflect2 "reflect"
	"testing"

	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests"
	comparable2 "github.com/ssvlabs/ssv-spec/types/testingutils/comparable"
)

// ValidationTest runs Operator.Validate on each operator, expecting the same error code for all.
type ValidationTest struct {
	Name              string
	Type              string
	Documentation     string
	Operators         []*types.Operator
	ExpectedErrorCode int
}

func (test *ValidationTest) TestName() string {
	return "operator validation " + test.Name
}

func (test *ValidationTest) Run(t *testing.T) {
	for _, operator := range test.Operators {
		tests.AssertErrorCode(t, test.ExpectedErrorCode, operator.Validate())
	}

	comparable2.CompareWithJson(t, test, test.TestName(), reflect2.TypeOf(test).String())
}

func NewValidationTest(name, documentation string, operators []*types.Operator, expectedErrorCode int) *ValidationTest {
	return &ValidationTest{
		Name:              name,
		Type:              testdoc.OperatorValidationTestType,
		Documentation:     documentation,
		Operators:         operators,
		ExpectedErrorCode: expectedErrorCode,
	}
}
