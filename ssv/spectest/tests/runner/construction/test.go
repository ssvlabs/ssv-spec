package runnerconstruction

import (
	"testing"

	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/ssvlabs/ssv-spec/ssv"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
	"github.com/stretchr/testify/require"
)

type RunnerConstructionSpecTest struct {
	Name          string
	Type          string
	Documentation string
	Shares        map[phase0.ValidatorIndex]*types.Share
	// BuilderEntries are the builder entries the proposer-preferences runner is configured with (SIP #94 §5).
	BuilderEntries []ssv.BuilderEntry `json:"BuilderEntries,omitempty"`
	RoleError      map[types.RunnerRole]string
	// RoleErrorCode is the error code construction must return for a role. A role listed here is checked by code
	// and not by error text.
	RoleErrorCode map[types.RunnerRole]int `json:"RoleErrorCode,omitempty"`
}

func (test *RunnerConstructionSpecTest) TestName() string {
	return "RunnerConstruction " + test.Name
}

func (test *RunnerConstructionSpecTest) Run(t *testing.T) {

	if len(test.RoleError) == 0 && len(test.RoleErrorCode) == 0 {
		panic("no roles")
	}

	for role, expectedError := range test.RoleError {
		// Construct runner and get construction error
		_, err := testingutils.ConstructBaseRunnerWithShareMapAndBuilderEntries(role, test.Shares, test.BuilderEntries)

		// Check error
		if len(expectedError) > 0 {
			require.Error(t, err)
			require.Contains(t, err.Error(), expectedError)
		} else {
			require.NoError(t, err)
		}
	}

	for role, expectedErrorCode := range test.RoleErrorCode {
		_, err := testingutils.ConstructBaseRunnerWithShareMapAndBuilderEntries(role, test.Shares, test.BuilderEntries)
		tests.AssertErrorCode(t, expectedErrorCode, err)
	}
}

func (test *RunnerConstructionSpecTest) GetPostState() (interface{}, error) {
	return nil, nil
}

func NewRunnerConstructionSpecTest(name, documentation string, shares map[phase0.ValidatorIndex]*types.Share, roleError map[types.RunnerRole]string) *RunnerConstructionSpecTest {
	return &RunnerConstructionSpecTest{
		Name:          name,
		Type:          testdoc.RunnerConstructionSpecTestType,
		Documentation: documentation,
		Shares:        shares,
		RoleError:     roleError,
	}
}
