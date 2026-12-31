package spectest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ssvlabs/ssv-spec/p2p/spectest/tests/msgvalidation"
	comparable "github.com/ssvlabs/ssv-spec/types/testingutils/comparable"
)

func TestAll(t *testing.T) {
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
	untypedTests := map[string]interface{}{}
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
	require.Len(t, untypedTests, len(AllTests))

	for name, test := range untypedTests {
		testName := test.(map[string]interface{})["Name"].(string)
		t.Run(testName, func(t *testing.T) {
			byts, err := json.Marshal(test)
			require.NoError(t, err)

			testType := strings.Split(name, "_")[0]
			switch testType {
			case reflect.TypeOf(&msgvalidation.SpecTest{}).String():
				typedTest := &msgvalidation.SpecTest{}
				require.NoError(t, json.Unmarshal(byts, &typedTest))
				typedTest.Run(t)
			case reflect.TypeOf(&msgvalidation.MultiSpecTest{}).String():
				typedTest := &msgvalidation.MultiSpecTest{}
				require.NoError(t, json.Unmarshal(byts, &typedTest))
				typedTest.Run(t)
			default:
				t.Fatalf("unknown test type %s", testType)
			}
		})
	}
}
