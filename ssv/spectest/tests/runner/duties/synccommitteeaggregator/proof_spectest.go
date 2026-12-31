package synccommitteeaggregator

import (
	"encoding/hex"
	"os"
	"reflect"
	"testing"

	"github.com/ssvlabs/ssv-spec/ssv"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/testingutils/comparable"

	"github.com/stretchr/testify/require"

	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

type SyncCommitteeAggregatorProofSpecTest struct {
	Name                    string
	Type                    string
	Documentation           string
	Messages                []*types.SignedSSVMessage
	PostDutyRunnerStateRoot string
	PostDutyRunnerState     string
	ProofRootsMap           map[string]bool // if true then root returned from beacon node will be an aggregator
	ExpectedError           string
	// ExpectedStartValue, when set, is the value the duty's QBFT instance must start with: the contributions of
	// the aggregator subnets only.
	ExpectedStartValue []byte `json:",omitempty"`
	PrivateKeys        *testingutils.PrivateKeyInfo

	// consts for proof spectest
	OperatorID types.OperatorID // used as the testing committee member's operator id
}

func (test *SyncCommitteeAggregatorProofSpecTest) TestName() string {
	return test.Name
}

func (test *SyncCommitteeAggregatorProofSpecTest) Run(t *testing.T) {
	test.overrideStateComparison(t)
	r, lastErr := test.runPreTesting()

	if len(test.ExpectedError) != 0 {
		require.EqualError(t, lastErr, test.ExpectedError)
	} else {
		require.NoError(t, lastErr)
	}

	if test.ExpectedStartValue != nil {
		require.NotNil(t, r.GetBaseRunner().State.RunningInstance, "no QBFT instance started")
		require.Equal(t, test.ExpectedStartValue, r.GetBaseRunner().State.RunningInstance.StartValue)
	}

	// post root
	postRoot, err := r.GetBaseRunner().State.GetRoot()
	require.NoError(t, err)
	require.EqualValues(t, test.PostDutyRunnerStateRoot, hex.EncodeToString(postRoot[:]))
}

func (test *SyncCommitteeAggregatorProofSpecTest) runPreTesting() (ssv.Runner, error) {
	ks := testingutils.Testing4SharesSet()
	committeeMember := testingutils.TestingCommitteeMember(ks)
	v := testingutils.BaseValidator(testingutils.KeySetForCommitteeMember(committeeMember))
	r := v.DutyRunners[types.RoleSyncCommitteeContribution]
	r.GetBeaconNode().(*testingutils.TestingBeaconNode).SetSyncCommitteeAggregatorRootHexes(test.ProofRootsMap)
	v.Beacon = r.GetBeaconNode()

	lastErr := v.StartDuty(&testingutils.TestingSyncCommitteeContributionDuty)
	for _, msg := range test.Messages {
		err := v.ProcessMessage(msg)
		if err != nil {
			lastErr = err
		}
	}
	return r, lastErr
}

func (test *SyncCommitteeAggregatorProofSpecTest) GetPostState() (interface{}, error) {
	runner, err := test.runPreTesting()
	return runner.GetBaseRunner().State, err
}

func (test *SyncCommitteeAggregatorProofSpecTest) overrideStateComparison(t *testing.T) {
	// override state comparison
	basedir, err := os.Getwd()
	require.NoError(t, err)
	postState, err := comparable.UnmarshalStateComparison(basedir, test.Name,
		reflect.TypeOf(test).String(), &ssv.State{})
	require.NoError(t, err)

	r, err2 := postState.GetRoot()
	require.NoError(t, err2)

	test.PostDutyRunnerStateRoot = hex.EncodeToString(r[:])
}

func NewSyncCommitteeAggregatorProofSpecTest(name, documentation string, messages []*types.SignedSSVMessage, postDutyRunnerStateRoot string, postDutyRunnerState string, proofRootsMap map[string]bool, expectedError string, ks *testingutils.TestKeySet) *SyncCommitteeAggregatorProofSpecTest {
	return &SyncCommitteeAggregatorProofSpecTest{
		Name:                    name,
		Type:                    testdoc.SyncCommitteeAggregatorProofSpecTestType,
		Documentation:           documentation,
		Messages:                messages,
		PostDutyRunnerStateRoot: postDutyRunnerStateRoot,
		PostDutyRunnerState:     postDutyRunnerState,
		ProofRootsMap:           proofRootsMap,
		ExpectedError:           expectedError,
		PrivateKeys:             testingutils.BuildPrivateKeyInfo(ks),

		// consts for proof spectest
		OperatorID: testingutils.TestingOperatorID,
	}
}
