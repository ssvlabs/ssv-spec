package spectest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/committee"
	runnerconstruction "github.com/ssvlabs/ssv-spec/ssv/spectest/tests/runner/construction"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/runner/duties/newduty"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/runner/duties/synccommitteeaggregator"
	"github.com/stretchr/testify/require"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/ssv"
	tests2 "github.com/ssvlabs/ssv-spec/ssv/spectest/tests"

	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/partialsigcontainer"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/valcheck"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
	comparable "github.com/ssvlabs/ssv-spec/types/testingutils/comparable"
)

func TestAll(t *testing.T) {
	t.Parallel()
	// Run reads the state_comparison fixtures, so stale ones fail TestAll too.
	comparable.LogStaleFixturesHintOnFailure(t)
	wait := sync.WaitGroup{}
	for _, testF := range AllTests {
		wait.Add(1)
		go func(f tests2.TestF) {
			test := f()
			t.Run(
				test.TestName(), func(t *testing.T) {
					test.Run(t)
				},
			)
			wait.Done()
		}(testF)
	}
	wait.Wait()
}
func TestJson(t *testing.T) {
	t.Parallel()
	comparable.LogStaleFixturesHintOnFailure(t)

	basedir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get working directory: %v", err)
	}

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
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	fmt.Printf("running %d tests\n", len(untypedTests))

	var wg sync.WaitGroup
	for name, test := range untypedTests {
		wg.Add(1)
		go func(name string, test interface{}) {
			defer wg.Done()
			parseAndTest(t, name, test)
		}(name, test)
	}

	wg.Wait()
}

// parseAndTest will parse and test the spec test.
func parseAndTest(t *testing.T, name string, test interface{}) {
	testName := test.(map[string]interface{})["Name"].(string)
	t.Run(
		testName, func(t *testing.T) {
			testType := strings.Split(name, "_")[0]
			switch testType {
			case reflect.TypeOf(&tests2.MsgProcessingSpecTest{}).String():
				typedTest := msgProcessingSpecTestFromMap(t, test.(map[string]interface{}))
				typedTest.Run(t)
			case reflect.TypeOf(&tests2.MultiMsgProcessingSpecTest{}).String():
				subtests := test.(map[string]interface{})["Tests"].([]interface{})
				typedTests := make([]*tests2.MsgProcessingSpecTest, 0)
				for _, subtest := range subtests {
					typedTests = append(typedTests, msgProcessingSpecTestFromMap(t, subtest.(map[string]interface{})))
				}

				typedTest := &tests2.MultiMsgProcessingSpecTest{
					Name:  test.(map[string]interface{})["Name"].(string),
					Tests: typedTests,
				}

				typedTest.Run(t)
			case reflect.TypeOf(&valcheck.SpecTest{}).String():
				byts, err := json.Marshal(test)
				require.NoError(t, err)
				typedTest := &valcheck.SpecTest{}
				require.NoError(t, json.Unmarshal(byts, &typedTest))

				typedTest.Run(t)
			case reflect.TypeOf(&valcheck.MultiSpecTest{}).String():
				byts, err := json.Marshal(test)
				require.NoError(t, err)
				typedTest := &valcheck.MultiSpecTest{}
				require.NoError(t, json.Unmarshal(byts, &typedTest))

				typedTest.Run(t)
			case reflect.TypeOf(&synccommitteeaggregator.SyncCommitteeAggregatorProofSpecTest{}).String():
				byts, err := json.Marshal(test)
				require.NoError(t, err)
				typedTest := &synccommitteeaggregator.SyncCommitteeAggregatorProofSpecTest{}
				require.NoError(t, json.Unmarshal(byts, &typedTest))

				typedTest.Run(t)
			case reflect.TypeOf(&newduty.MultiStartNewRunnerDutySpecTest{}).String():
				subtests := test.(map[string]interface{})["Tests"].([]interface{})
				typedTests := make([]*newduty.StartNewRunnerDutySpecTest, 0)
				for _, subtest := range subtests {
					typedTests = append(typedTests, newRunnerDutySpecTestFromMap(t, subtest.(map[string]interface{})))
				}

				typedTest := &newduty.MultiStartNewRunnerDutySpecTest{
					Name:  test.(map[string]interface{})["Name"].(string),
					Tests: typedTests,
				}

				typedTest.Run(t)
			case reflect.TypeOf(&partialsigcontainer.PartialSigContainerTest{}).String():
				byts, err := json.Marshal(test)
				require.NoError(t, err)
				typedTest := &partialsigcontainer.PartialSigContainerTest{}
				require.NoError(t, json.Unmarshal(byts, &typedTest))

				typedTest.Run(t)
			case reflect.TypeOf(&committee.CommitteeSpecTest{}).String():
				typedTest := committeeSpecTestFromMap(t, test.(map[string]interface{}))
				typedTest.Run(t)
			case reflect.TypeOf(&committee.MultiCommitteeSpecTest{}).String():
				subtests := test.(map[string]interface{})["Tests"].([]interface{})
				typedTests := make([]*committee.CommitteeSpecTest, 0)
				for _, subtest := range subtests {
					typedTests = append(typedTests, committeeSpecTestFromMap(t, subtest.(map[string]interface{})))
				}

				typedTest := &committee.MultiCommitteeSpecTest{
					Name:  test.(map[string]interface{})["Name"].(string),
					Tests: typedTests,
				}

				typedTest.Run(t)
			case reflect.TypeOf(&runnerconstruction.RunnerConstructionSpecTest{}).String():
				byts, err := json.Marshal(test)
				require.NoError(t, err)
				typedTest := &runnerconstruction.RunnerConstructionSpecTest{}
				require.NoError(t, json.Unmarshal(byts, &typedTest))

				typedTest.Run(t)
			default:
				t.Fatalf("unsupported test type %s", testType)
			}
		},
	)
}

func newRunnerDutySpecTestFromMap(t *testing.T, m map[string]interface{}) *newduty.StartNewRunnerDutySpecTest {
	runnerMap := m["Runner"].(map[string]interface{})
	baseRunnerMap := runnerMap["BaseRunner"].(map[string]interface{})

	var testDuty types.Duty
	if _, ok := m["CommitteeDuty"]; ok {
		byts, err := json.Marshal(m["CommitteeDuty"])
		if err != nil {
			panic("cant marshal committee duty")
		}
		committeeDuty := &types.CommitteeDuty{}
		err = json.Unmarshal(byts, committeeDuty)
		if err != nil {
			panic("cant unmarshal committee duty")
		}
		testDuty = committeeDuty
	} else if _, ok := m["ValidatorDuty"]; ok {
		byts, err := json.Marshal(m["ValidatorDuty"])
		if err != nil {
			panic("cant marshal beacon duty")
		}
		duty := &types.ValidatorDuty{}
		err = json.Unmarshal(byts, duty)
		if err != nil {
			panic("cant unmarshal beacon duty")
		}
		testDuty = duty
	} else if _, ok := m["AggregatorCommitteeDuty"]; ok {
		byts, err := json.Marshal(m["AggregatorCommitteeDuty"])
		if err != nil {
			panic("cant marshal aggregator committee duty")
		}
		duty := &types.AggregatorCommitteeDuty{}
		err = json.Unmarshal(byts, duty)
		if err != nil {
			panic("cant unmarshal aggregator committee duty")
		}
		testDuty = duty
	} else {
		panic("no beacon or committee duty")
	}

	outputMsgs := make([]*types.PartialSignatureMessages, 0)
	if m["OutputMessages"] != nil {
		for _, msg := range m["OutputMessages"].([]interface{}) {
			byts, _ := json.Marshal(msg)
			typedMsg := &types.PartialSignatureMessages{}
			require.NoError(t, json.Unmarshal(byts, typedMsg))
			outputMsgs = append(outputMsgs, typedMsg)
		}
	}

	shareInstance := &types.Share{}
	for _, share := range baseRunnerMap["Share"].(map[string]interface{}) {
		shareBytes, err := json.Marshal(share)
		if err != nil {
			panic(err)
		}
		err = json.Unmarshal(shareBytes, shareInstance)
		if err != nil {
			panic(err)
		}
	}

	var beaconNode *tests2.BeaconNodeBehaviour
	if m["BeaconNode"] != nil {
		byts, err := json.Marshal(m["BeaconNode"])
		require.NoError(t, err)
		beaconNode = &tests2.BeaconNodeBehaviour{}
		require.NoError(t, json.Unmarshal(byts, beaconNode))
	}

	ks := testingutils.KeySetForShare(shareInstance)

	runner := fixRunnerForRun(t, runnerMap, ks)

	return &newduty.StartNewRunnerDutySpecTest{
		Name:                    m["Name"].(string),
		Duty:                    testDuty,
		Runner:                  runner,
		Threshold:               ks.Threshold,
		PostDutyRunnerStateRoot: m["PostDutyRunnerStateRoot"].(string),
		ExpectedErrorCode:       int(m["ExpectedErrorCode"].(float64)),
		OutputMessages:          outputMsgs,
		BeaconNode:              beaconNode,
	}
}

func msgProcessingSpecTestFromMap(t *testing.T, m map[string]interface{}) *tests2.MsgProcessingSpecTest {
	runnerMap := m["Runner"].(map[string]interface{})
	baseRunnerMap := runnerMap["BaseRunner"].(map[string]interface{})

	var testDuty types.Duty
	if _, ok := m["CommitteeDuty"]; ok {
		byts, err := json.Marshal(m["CommitteeDuty"])
		if err != nil {
			panic("cant marshal committee duty")
		}
		committeeDuty := &types.CommitteeDuty{}
		err = json.Unmarshal(byts, committeeDuty)
		if err != nil {
			panic("cant unmarshal committee duty")
		}
		testDuty = committeeDuty
	} else if _, ok := m["ValidatorDuty"]; ok {
		byts, err := json.Marshal(m["ValidatorDuty"])
		if err != nil {
			panic("cant marshal beacon duty")
		}
		duty := &types.ValidatorDuty{}
		err = json.Unmarshal(byts, duty)
		if err != nil {
			panic("cant unmarshal beacon duty")
		}
		testDuty = duty
	} else if _, ok := m["AggregatorCommitteeDuty"]; ok {
		byts, err := json.Marshal(m["AggregatorCommitteeDuty"])
		if err != nil {
			panic("cant marshal aggregator committee duty")
		}
		duty := &types.AggregatorCommitteeDuty{}
		err = json.Unmarshal(byts, duty)
		if err != nil {
			panic("cant unmarshal aggregator committee duty")
		}
		testDuty = duty
	} else {
		panic("no beacon or committee duty")
	}

	signedMsgs := func(field string) []*types.SignedSSVMessage {
		ret := make([]*types.SignedSSVMessage, 0)
		if m[field] == nil {
			return ret
		}
		for _, msg := range m[field].([]interface{}) {
			byts, _ := json.Marshal(msg)
			typedMsg := &types.SignedSSVMessage{}
			require.NoError(t, json.Unmarshal(byts, typedMsg))
			ret = append(ret, typedMsg)
		}
		return ret
	}
	preDutyMsgs := signedMsgs("PreDutyMessages")
	msgs := signedMsgs("Messages")

	outputMsgs := make([]*types.PartialSignatureMessages, 0)
	if m["OutputMessages"] != nil {
		for _, msg := range m["OutputMessages"].([]interface{}) {
			byts, _ := json.Marshal(msg)
			typedMsg := &types.PartialSignatureMessages{}
			require.NoError(t, json.Unmarshal(byts, typedMsg))
			outputMsgs = append(outputMsgs, typedMsg)
		}
	}

	beaconBroadcastedRoots := make([]string, 0)
	if m["BeaconBroadcastedRoots"] != nil {
		for _, r := range m["BeaconBroadcastedRoots"].([]interface{}) {
			beaconBroadcastedRoots = append(beaconBroadcastedRoots, r.(string))
		}
	}

	shareInstance := &types.Share{}
	for _, share := range baseRunnerMap["Share"].(map[string]interface{}) {
		shareBytes, err := json.Marshal(share)
		if err != nil {
			panic(err)
		}
		err = json.Unmarshal(shareBytes, shareInstance)
		if err != nil {
			panic(err)
		}
	}

	beaconAggregators := make([]phase0.CommitteeIndex, 0)
	beaconAggregatorsValues := make([]bool, 0)
	if m["BeaconAggregators"] != nil && m["BeaconAggregatorsValues"] != nil {
		for i, idx := range m["BeaconAggregators"].([]interface{}) {
			beaconAggregators = append(beaconAggregators, phase0.CommitteeIndex(idx.(float64)))
			beaconAggregatorsValues = append(beaconAggregatorsValues, m["BeaconAggregatorsValues"].([]interface{})[i].(bool))
		}
	}

	orderedBeaconBroadcastedRoots, _ := m["OrderedBeaconBroadcastedRoots"].(bool)

	var qbftProposals [][]byte
	if m["QBFTProposals"] != nil {
		byts, err := json.Marshal(m["QBFTProposals"])
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(byts, &qbftProposals))
	}

	var beaconNode *tests2.BeaconNodeBehaviour
	if m["BeaconNode"] != nil {
		byts, err := json.Marshal(m["BeaconNode"])
		require.NoError(t, err)
		beaconNode = &tests2.BeaconNodeBehaviour{}
		require.NoError(t, json.Unmarshal(byts, beaconNode))
	}

	var signer *tests2.SignerBehaviour
	if m["Signer"] != nil {
		byts, err := json.Marshal(m["Signer"])
		require.NoError(t, err)
		signer = &tests2.SignerBehaviour{}
		require.NoError(t, json.Unmarshal(byts, signer))
	}

	var network *tests2.NetworkBehaviour
	if m["Network"] != nil {
		byts, err := json.Marshal(m["Network"])
		require.NoError(t, err)
		network = &tests2.NetworkBehaviour{}
		require.NoError(t, json.Unmarshal(byts, network))
	}

	ks := testingutils.KeySetForShare(shareInstance)

	// runner
	runner := fixRunnerForRun(t, runnerMap, ks)

	return &tests2.MsgProcessingSpecTest{
		Name:                          m["Name"].(string),
		Duty:                          testDuty,
		Runner:                        runner,
		PreDutyMessages:               preDutyMsgs,
		Messages:                      msgs,
		DecidedSlashable:              m["DecidedSlashable"].(bool),
		PostDutyRunnerStateRoot:       m["PostDutyRunnerStateRoot"].(string),
		DontStartDuty:                 m["DontStartDuty"].(bool),
		ExpectedErrorCode:             int(m["ExpectedErrorCode"].(float64)),
		OutputMessages:                outputMsgs,
		BeaconBroadcastedRoots:        beaconBroadcastedRoots,
		OrderedBeaconBroadcastedRoots: orderedBeaconBroadcastedRoots,
		QBFTProposals:                 qbftProposals,
		BeaconAggregators:             beaconAggregators,
		BeaconAggregatorsValues:       beaconAggregatorsValues,
		BeaconNode:                    beaconNode,
		Signer:                        signer,
		Network:                       network,
	}
}

func committeeSpecTestFromMap(t *testing.T, m map[string]interface{}) *committee.CommitteeSpecTest {
	committeeMap := m["Committee"].(map[string]interface{})

	inputs := make([]interface{}, 0)
	for _, input := range m["Input"].([]interface{}) {
		byts, err := json.Marshal(input)
		if err != nil {
			panic(err)
		}

		var getDecoder = func() *json.Decoder {
			decoder := json.NewDecoder(strings.NewReader(string(byts)))
			decoder.DisallowUnknownFields()
			return decoder
		}

		// Try to decode as generic map first to check duty type
		var dutyCheck map[string]interface{}
		err = json.Unmarshal(byts, &dutyCheck)
		if err == nil {
			if validatorDuties, ok := dutyCheck["ValidatorDuties"].([]interface{}); ok && len(validatorDuties) > 0 {
				// Check the type of the first validator duty
				firstDuty := validatorDuties[0].(map[string]interface{})
				if dutyType, ok := firstDuty["Type"].(float64); ok {
					// Type 1 is BNRoleAggregator, Type 4 is BNRoleSyncCommitteeContribution
					if int(dutyType) == int(types.BNRoleAggregator) || int(dutyType) == int(types.BNRoleSyncCommitteeContribution) {
						// This is an aggregator committee duty
						aggregatorCommitteeDuty := &types.AggregatorCommitteeDuty{}
						err = json.Unmarshal(byts, &aggregatorCommitteeDuty)
						if err == nil {
							inputs = append(inputs, aggregatorCommitteeDuty)
							continue
						}
					}
				}
			}
		}

		// Try regular committee duty
		committeeDuty := &types.CommitteeDuty{}
		err = getDecoder().Decode(&committeeDuty)
		if err == nil {
			inputs = append(inputs, committeeDuty)
			continue
		}

		duty := &types.ValidatorDuty{}
		err = getDecoder().Decode(&duty)
		if err == nil {
			inputs = append(inputs, duty)
			continue
		}

		msg := &types.SignedSSVMessage{}
		err = getDecoder().Decode(&msg)
		if err == nil {
			inputs = append(inputs, msg)
			continue
		}

		panic(fmt.Sprintf("Unsupported input: %T\n", input))
	}

	outputMsgs := make([]*types.PartialSignatureMessages, 0)
	if m["OutputMessages"] != nil {
		for _, msg := range m["OutputMessages"].([]interface{}) {
			byts, _ := json.Marshal(msg)
			typedMsg := &types.PartialSignatureMessages{}
			require.NoError(t, json.Unmarshal(byts, typedMsg))
			outputMsgs = append(outputMsgs, typedMsg)
		}
	}

	beaconBroadcastedRoots := make([]string, 0)
	if m["BeaconBroadcastedRoots"] != nil {
		for _, r := range m["BeaconBroadcastedRoots"].([]interface{}) {
			beaconBroadcastedRoots = append(beaconBroadcastedRoots, r.(string))
		}
	}

	c := fixCommitteeForRun(t, committeeMap)

	return &committee.CommitteeSpecTest{
		Name:                   m["Name"].(string),
		Committee:              c,
		Input:                  inputs,
		PostDutyCommitteeRoot:  m["PostDutyCommitteeRoot"].(string),
		OutputMessages:         outputMsgs,
		BeaconBroadcastedRoots: beaconBroadcastedRoots,
		ExpectedErrorCode:      int(m["ExpectedErrorCode"].(float64)),
	}
}

func fixCommitteeForRun(t *testing.T, committeeMap map[string]interface{}) *ssv.Committee {

	byts, _ := json.Marshal(committeeMap)
	c := &ssv.Committee{}
	require.NoError(t, json.Unmarshal(byts, c))

	c.CreateAggregatorCommitteeRunnerFn = func(shareMap map[phase0.ValidatorIndex]*types.Share) ssv.Runner {
		return testingutils.AggregatorCommitteeRunnerWithShareMap(shareMap)
	}
	c.CreateCommitteeRunnerFn = func(shareMap map[phase0.ValidatorIndex]*types.Share) ssv.Runner {
		return testingutils.CommitteeRunnerWithShareMap(shareMap)
	}

	for slot := range c.CommitteeRunners {
		runner := c.CommitteeRunners[slot]

		var shareInstance *types.Share
		for _, share := range runner.(*ssv.CommitteeRunner).BaseRunner.Share {
			shareInstance = share
			break
		}

		fixedRunner := fixRunnerForRun(
			t,
			committeeMap["CommitteeRunners"].(map[string]interface{})[fmt.Sprintf("%v", slot)].(map[string]interface{}),
			testingutils.KeySetForShare(shareInstance),
		)
		c.CommitteeRunners[slot] = fixedRunner
	}
	for slot := range c.AggregatorCommitteeRunners {
		runner := c.AggregatorCommitteeRunners[slot]

		var shareInstance *types.Share
		for _, share := range runner.(*ssv.AggregatorCommitteeRunner).BaseRunner.Share {
			shareInstance = share
			break
		}

		fixedRunner := fixRunnerForRun(
			t,
			committeeMap["AggregatorCommitteeRunners"].(map[string]interface{})[fmt.Sprintf("%v", slot)].(map[string]interface{}),
			testingutils.KeySetForShare(shareInstance),
		)
		c.AggregatorCommitteeRunners[slot] = fixedRunner
	}

	return c
}

func fixRunnerForRun(t *testing.T, runnerMap map[string]interface{}, ks *testingutils.TestKeySet) ssv.Runner {
	baseRunnerMap := runnerMap["BaseRunner"].(map[string]interface{})

	base := &ssv.BaseRunner{}
	byts, _ := json.Marshal(baseRunnerMap)
	require.NoError(t, json.Unmarshal(byts, &base))

	ret := baseRunnerForRole(base.RunnerRoleType, base, ks)
	fixRunnerRoleSpecificState(t, ret, runnerMap, ks)

	if ret.GetBaseRunner().QBFTController != nil {
		ret.GetBaseRunner().QBFTController = fixControllerForRun(t, ret, ret.GetBaseRunner().QBFTController, ks)
		if ret.GetBaseRunner().State != nil {
			if ret.GetBaseRunner().State.RunningInstance != nil {
				committeeMember := testingutils.TestingCommitteeMember(ks)
				ret.GetBaseRunner().State.RunningInstance = fixInstanceForRun(
					t,
					ret.GetBaseRunner().State.RunningInstance,
					ret.GetBaseRunner().QBFTController,
					committeeMember,
				)
			}
		}
	}

	return ret
}

func fixControllerForRun(t *testing.T, runner ssv.Runner, contr *qbft.Controller, ks *testingutils.TestKeySet) *qbft.Controller {
	config := testingutils.TestingConfig(ks)
	config.ValueCheckF = runner.GetValCheckF()
	// QBFT broadcasts go to the runner's network, as in the constructed runners, so QBFTProposals see them.
	config.Network = runner.GetNetwork()
	newContr := qbft.NewController(
		contr.Identifier,
		contr.CommitteeMember,
		config,
		testingutils.TestingOperatorSigner(ks),
	)
	newContr.Height = contr.Height
	newContr.StoredInstances = contr.StoredInstances

	for i, inst := range newContr.StoredInstances {
		if inst == nil {
			continue
		}
		committeeMember := testingutils.TestingCommitteeMember(ks)
		newContr.StoredInstances[i] = fixInstanceForRun(t, inst, newContr, committeeMember)
	}
	return newContr
}

func fixInstanceForRun(t *testing.T, inst *qbft.Instance, contr *qbft.Controller, share *types.CommitteeMember) *qbft.Instance {
	newInst := qbft.NewInstance(
		contr.GetConfig(),
		share,
		contr.Identifier,
		contr.Height,
		contr.OperatorSigner,
	)

	newInst.State.DecidedValue = inst.State.DecidedValue
	newInst.State.Decided = inst.State.Decided
	newInst.State.CommitteeMember = inst.State.CommitteeMember
	newInst.State.Round = inst.State.Round
	newInst.State.Height = inst.State.Height
	newInst.State.ProposalAcceptedForCurrentRound = inst.State.ProposalAcceptedForCurrentRound
	newInst.State.ID = inst.State.ID
	newInst.State.LastPreparedValue = inst.State.LastPreparedValue
	newInst.State.LastPreparedRound = inst.State.LastPreparedRound
	newInst.State.ProposeContainer = inst.State.ProposeContainer
	newInst.State.PrepareContainer = inst.State.PrepareContainer
	newInst.State.CommitContainer = inst.State.CommitContainer
	newInst.State.RoundChangeContainer = inst.State.RoundChangeContainer
	newInst.StartValue = inst.StartValue
	return newInst
}

// fixRunnerRoleSpecificState restores runner state living outside BaseRunner (baseRunnerForRole
// rebuilds only that): the PTC attester's frozen observation and retained partials, and the
// proposer-preferences dispatcher's retained partials and per-slot sub-runners (each grafted onto a
// dependency-complete sub-runner the same way).
func fixRunnerRoleSpecificState(t *testing.T, runner ssv.Runner, runnerMap map[string]interface{}, ks *testingutils.TestKeySet) {
	switch r := runner.(type) {
	case *ssv.PTCAttesterRunner:
		if raw, ok := runnerMap["PayloadAttestationData"]; ok && raw != nil {
			byts, _ := json.Marshal(raw)
			data := &gloas.PayloadAttestationData{}
			require.NoError(t, json.Unmarshal(byts, data))
			r.PayloadAttestationData = data
		}
		r.PendingPartials = pendingPartialsFromMap(t, runnerMap)
	case *ssv.ProposerPreferencesRunner:
		// Restore the §5 config first: NewSlotRunner below (and any re-run of the duty) reads the builder
		// entries off the dispatcher to re-freeze the auth round, and the gas-limit config to re-derive the
		// preference.
		if entriesRaw, ok := runnerMap["BuilderEntries"]; ok && entriesRaw != nil {
			byts, _ := json.Marshal(entriesRaw)
			entries := []ssv.BuilderEntry{}
			require.NoError(t, json.Unmarshal(byts, &entries))
			r.BuilderEntries = entries
		}
		if gasLimitRaw, ok := runnerMap["GasLimit"]; ok && gasLimitRaw != nil {
			byts, _ := json.Marshal(gasLimitRaw)
			require.NoError(t, json.Unmarshal(byts, &r.GasLimit))
		}
		if scheduleRaw, ok := runnerMap["GasLimitSchedule"]; ok && scheduleRaw != nil {
			byts, _ := json.Marshal(scheduleRaw)
			schedule := []ssv.GasLimitScheduleEntry{}
			require.NoError(t, json.Unmarshal(byts, &schedule))
			r.GasLimitSchedule = schedule
		}
		r.PendingPartials = pendingPartialsFromMap(t, runnerMap)
		raw, ok := runnerMap["BySlot"].(map[string]interface{})
		if !ok {
			return
		}
		for _, subRaw := range raw {
			subMap, ok := subRaw.(map[string]interface{})
			if !ok || subMap["BaseRunner"] == nil {
				continue
			}
			subBase := &ssv.BaseRunner{}
			byts, _ := json.Marshal(subMap["BaseRunner"])
			require.NoError(t, json.Unmarshal(byts, subBase))

			sub := r.NewSlotRunner()
			sub.BaseRunner = subBase
			if prefRaw, ok := subMap["ProposerPreferences"]; ok && prefRaw != nil {
				byts, _ := json.Marshal(prefRaw)
				pref := &gloas.ProposerPreferences{}
				require.NoError(t, json.Unmarshal(byts, pref))
				sub.ProposerPreferences = pref
			}
			if authsRaw, ok := subMap["BuilderRequestAuths"]; ok && authsRaw != nil {
				byts, _ := json.Marshal(authsRaw)
				auths := []*gloas.BuilderRequestAuth{}
				require.NoError(t, json.Unmarshal(byts, &auths))
				sub.BuilderRequestAuths = auths
			}
			r.BySlot[subBase.State.StartingDuty.DutySlot()] = sub
		}
	}
}

// pendingPartialsFromMap decodes a runner's retained partials, nil when the JSON omits them. Nil, and not the
// constructor's empty map, so that the run retains into a nil map as a runner decoded from JSON does.
func pendingPartialsFromMap(t *testing.T, runnerMap map[string]interface{}) map[phase0.Slot][]*types.PartialSignatureMessages {
	raw, ok := runnerMap["PendingPartials"]
	if !ok || raw == nil {
		return nil
	}
	byts, _ := json.Marshal(raw)
	pending := map[phase0.Slot][]*types.PartialSignatureMessages{}
	require.NoError(t, json.Unmarshal(byts, &pending))
	return pending
}

func baseRunnerForRole(role types.RunnerRole, base *ssv.BaseRunner, ks *testingutils.TestKeySet) ssv.Runner {
	switch role {
	case types.RoleCommittee:
		ret := testingutils.CommitteeRunner(ks)
		ret.(*ssv.CommitteeRunner).BaseRunner = base
		return ret
	case types.RoleProposer:
		ret := testingutils.ProposerRunner(ks)
		ret.(*ssv.ProposerRunner).BaseRunner = base
		return ret
	case types.RoleAggregatorCommittee:
		ret := testingutils.AggregatorCommitteeRunner(ks)
		ret.(*ssv.AggregatorCommitteeRunner).BaseRunner = base
		return ret
	case types.RoleVoluntaryExit:
		ret := testingutils.VoluntaryExitRunner(ks)
		ret.(*ssv.VoluntaryExitRunner).BaseRunner = base
		return ret
	case types.RolePTCAttester:
		ret := testingutils.PTCAttesterRunner(ks)
		ret.(*ssv.PTCAttesterRunner).BaseRunner = base
		return ret
	case types.RoleProposerPreferences:
		ret := testingutils.ProposerPreferencesRunner(ks)
		ret.(*ssv.ProposerPreferencesRunner).BaseRunner = base
		return ret
	case testingutils.UnknownDutyType:
		ret := testingutils.UnknownDutyTypeRunner(ks)
		ret.(*ssv.CommitteeRunner).BaseRunner = base
		return ret
	default:
		panic("unknown beacon role")
	}
}
