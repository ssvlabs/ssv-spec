package spectest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ssvlabs/ssv-spec/types/spectest/tests/beacon"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/beaconvote"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/blindedexecutionpayloadenvelope"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/builderrequestauth"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/committeemember"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/duty"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/encryption"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/maxmsgsize"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/operator"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/partialsigmessage"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/payloadattestationdata"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/payloadattestationmessage"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/proposerpreferences"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/share"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/signedbeaconblock"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/signedbuilderrequestauth"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/signedexecutionpayloadbid"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/signedproposerpreferences"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/signedssvmsg"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/ssvmsg"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/validatorconsensusdata"
	consensusdataproposer "github.com/ssvlabs/ssv-spec/types/spectest/tests/validatorconsensusdata/proposer"
	comparable "github.com/ssvlabs/ssv-spec/types/testingutils/comparable"
)

func TestAll(t *testing.T) {
	// Run reads the state_comparison fixtures, so stale ones fail TestAll too.
	comparable.LogStaleFixturesHintOnFailure(t)
	for _, test := range AllTests {
		t.Run(test.TestName(), func(t *testing.T) {
			test.Run(t)
		})
	}
}

func TestJson(t *testing.T) {
	comparable.LogStaleFixturesHintOnFailure(t)
	basedir, _ := os.Getwd()
	specTestsDir, err := comparable.SpecTestsDirFrom(basedir)
	if err != nil {
		t.Fatalf("Failed to resolve spec-tests dir: %v", err)
	}
	path := filepath.Join(specTestsDir, "tests.json")
	// Raw, so each test decodes straight into its type; a generic decode rounds uint64s through float64
	untypedTests := map[string]json.RawMessage{}
	byteValue, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			if os.Getenv("CI") != "" {
				t.Fatalf("missing %s in CI; generate it with `make generate-jsons`", path)
			}
			t.Skipf("missing %s; generate it with `make generate-jsons`", path)
		}
		t.Fatalf("failed to read %s: %v", path, err)
	}

	if err := json.Unmarshal(byteValue, &untypedTests); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	fmt.Printf("running %d tests\n", len(untypedTests))
	for key, test := range untypedTests {
		// A key is the test's type and its full name, joined by "_"
		testType, testName, _ := strings.Cut(key, "_")
		t.Run(testName, func(t *testing.T) {
			typedTest := newJSONTest(testType)
			if typedTest == nil {
				t.Fatalf("unsupported test type %s", testType)
			}
			require.NoError(t, json.Unmarshal(test, typedTest))
			typedTest.Run(t)
		})
	}
}

// newJSONTest returns an empty test of the type a tests.json key starts with, or nil if unsupported.
func newJSONTest(testType string) SpecTest {
	for _, test := range []SpecTest{
		&consensusdataproposer.ProposerSpecTest{},
		&validatorconsensusdata.EncodingTest{},
		&partialsigmessage.EncodingTest{},
		&share.EncodingTest{},
		&ssvmsg.EncodingTest{},
		&encryption.EncryptionSpecTest{},
		&beacon.DepositDataSpecTest{},
		&signedssvmsg.EncodingTest{},
		&signedssvmsg.SignedSSVMessageTest{},
		&validatorconsensusdata.ValidatorConsensusDataTest{},
		&partialsigmessage.MsgSpecTest{},
		&committeemember.CommitteeMemberTest{},
		&ssvmsg.SSVMessageTest{},
		&duty.DutySpecTest{},
		&beaconvote.EncodingTest{},
		&payloadattestationdata.EncodingTest{},
		&signedbeaconblock.EncodingTest{},
		&signedexecutionpayloadbid.EncodingTest{},
		&blindedexecutionpayloadenvelope.EncodingTest{},
		&payloadattestationmessage.EncodingTest{},
		&proposerpreferences.EncodingTest{},
		&signedproposerpreferences.EncodingTest{},
		&builderrequestauth.EncodingTest{},
		&signedbuilderrequestauth.EncodingTest{},
		&maxmsgsize.StructureSizeTest{},
		&beaconvote.ValidationTest{},
		&committeemember.ValidationTest{},
		&share.ValidationTest{},
		&duty.ValidationTest{},
		&operator.ValidationTest{},
	} {
		if reflect.TypeOf(test).String() == testType {
			return test
		}
	}
	return nil
}
