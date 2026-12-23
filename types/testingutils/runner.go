package testingutils

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/ssv"
	"github.com/ssvlabs/ssv-spec/types"
)

var TestingHighestDecidedSlot = phase0.Slot(0)

// committeeVoteValueCheckF is BeaconVoteValueCheckF at the running duty's slot, which goes into the slashability
// data. The slot resolves at call time because the runner and its QBFT config are built before the duty is
// known (production builds the check per duty).
func committeeVoteValueCheckF(
	signer types.BeaconSigner,
	slotF func() phase0.Slot,
	sharePublicKeys []types.ShareValidatorPK,
	expectedSource phase0.Epoch,
	expectedTarget phase0.Epoch,
) qbft.ProposedValueCheckF {
	return func(data []byte) error {
		// No view of the slot's block: the testing runners skip the same-slot rule (SIP #94 §2).
		return ssv.BeaconVoteValueCheckF(signer, slotF(), sharePublicKeys, expectedSource, expectedTarget, nil)(data)
	}
}

// committeeDutySlotF resolves the running duty's slot for the committee value check.
//
// A missing runner means the construction site never back-patched the reference, which would silently
// validate every duty against TestingDutySlot. That is a wiring bug, so fail loudly rather than fall back.
// Not having started a duty yet is legitimate (e.g. DontStartDuty tests) and keeps the previous
// TestingDutySlot behaviour.
func committeeDutySlotF(runner *ssv.Runner) func() phase0.Slot {
	return func() phase0.Slot {
		if runner == nil || *runner == nil {
			panic("committee value check has no runner: the value check was built without back-patching the runner reference")
		}
		state := (*runner).GetBaseRunner().State
		if state == nil || state.StartingDuty == nil {
			return TestingDutySlot
		}
		return state.StartingDuty.DutySlot()
	}
}

// runningDutySlotF resolves the running duty's slot for the running-slot bind of the proposer and aggregator
// value checks (ProposerValueCheckF, AggregatorValueCheckF). It reports 0 — "no running duty" — when the
// runner has not started one, so the bind is skipped rather than compared against a stand-in slot; a duty of
// slot 0, the genesis slot, skips it too. A missing runner means the construction site never back-patched
// the reference, a wiring bug, so it fails loudly rather than silently skipping the bind on every value.
func runningDutySlotF(runner *ssv.Runner) func() phase0.Slot {
	return func() phase0.Slot {
		if runner == nil || *runner == nil {
			panic("value check has no runner: the value check was built without back-patching the runner reference")
		}
		state := (*runner).GetBaseRunner().State
		if state == nil || state.StartingDuty == nil {
			return 0
		}
		return state.StartingDuty.DutySlot()
	}
}

var CommitteeRunner = func(keySet *TestKeySet) ssv.Runner {
	return baseRunner(types.RoleCommittee, keySet)
}

var CommitteeRunnerWithShareMap = func(shareMap map[phase0.ValidatorIndex]*types.Share) ssv.Runner {
	return baseRunnerWithShareMap(types.RoleCommittee, shareMap)
}

var AttesterRunner7Operators = func(keySet *TestKeySet) ssv.Runner {
	return baseRunner(types.RoleCommittee, keySet)
}

var ProposerRunner = func(keySet *TestKeySet) ssv.Runner {
	return baseRunner(types.RoleProposer, keySet)
}

var AggregatorRunner = func(keySet *TestKeySet) ssv.Runner {
	return baseRunner(types.RoleAggregator, keySet)
}

var SyncCommitteeRunner = func(keySet *TestKeySet) ssv.Runner {
	return baseRunner(types.RoleCommittee, keySet)
}

var SyncCommitteeContributionRunner = func(keySet *TestKeySet) ssv.Runner {
	return baseRunner(types.RoleSyncCommitteeContribution, keySet)
}

var VoluntaryExitRunner = func(keySet *TestKeySet) ssv.Runner {
	return baseRunner(types.RoleVoluntaryExit, keySet)
}

var PTCAttesterRunner = func(keySet *TestKeySet) ssv.Runner {
	return baseRunner(types.RolePTCAttester, keySet)
}

var ProposerPreferencesRunner = func(keySet *TestKeySet) ssv.Runner {
	return baseRunner(types.RoleProposerPreferences, keySet)
}

// TestingBuilderEntries are two distinct-data builder entries for the §5 builder-request-auth round: two
// distinct auth data means two frozen BuilderRequestAuths and two independent per-root quorums.
var TestingBuilderEntries = []ssv.BuilderEntry{
	{Data: []byte("builder-auth-token-1"), URL: "https://builder-1.example"},
	{Data: []byte("builder-auth-token-2"), URL: "https://builder-2.example"},
}

// ProposerPreferencesRunnerWithBuilderEntries builds a proposer-preferences runner with TestingBuilderEntries
// configured, so executing the duty also runs the §5 builder-request-auth round.
var ProposerPreferencesRunnerWithBuilderEntries = func(keySet *TestKeySet) ssv.Runner {
	return proposerPreferencesRunner(keySet, proposerPreferencesConfig{builderEntries: TestingBuilderEntries})
}

// ProposerPreferencesRunnerWithGasLimit builds a proposer-preferences runner with an operator-configured gas limit
// (zero for none) and a gas-limit schedule (SIP #94 §5).
var ProposerPreferencesRunnerWithGasLimit = func(keySet *TestKeySet, gasLimit uint64, schedule []ssv.GasLimitScheduleEntry) ssv.Runner {
	return proposerPreferencesRunner(keySet, proposerPreferencesConfig{gasLimit: gasLimit, gasLimitSchedule: schedule})
}

// proposerPreferencesConfig is the static config a proposer-preferences runner is built with (SIP #94 §5); the
// other roles ignore it. The helpers pass it through the constructor, so a constructor that drops any of it fails
// the vectors.
type proposerPreferencesConfig struct {
	gasLimit         uint64
	gasLimitSchedule []ssv.GasLimitScheduleEntry
	builderEntries   []ssv.BuilderEntry
}

func proposerPreferencesRunner(keySet *TestKeySet, config proposerPreferencesConfig) ssv.Runner {
	runner, err := constructBaseRunnerFromKeySet(types.RoleProposerPreferences, keySet, config)
	if err != nil {
		panic(err)
	}
	return runner
}

var UnknownDutyTypeRunner = func(keySet *TestKeySet) ssv.Runner {
	return baseRunner(UnknownDutyType, keySet)
}

var baseRunnerWithShareMap = func(role types.RunnerRole, shareMap map[phase0.ValidatorIndex]*types.Share) ssv.Runner {
	runner, err := ConstructBaseRunnerWithShareMap(role, shareMap)
	if err != nil {
		panic(err)
	}
	return runner
}

var ConstructBaseRunnerWithShareMap = func(role types.RunnerRole, shareMap map[phase0.ValidatorIndex]*types.Share) (ssv.Runner, error) {
	return ConstructBaseRunnerWithShareMapAndBeaconNode(role, shareMap, NewTestingBeaconNode())
}

var ConstructBaseRunnerWithShareMapAndBeaconNode = func(role types.RunnerRole, shareMap map[phase0.ValidatorIndex]*types.Share, beacon ssv.BeaconNode) (ssv.Runner, error) {
	return constructBaseRunner(role, shareMap, beacon, nil)
}

// ConstructBaseRunnerWithShareMapAndBuilderEntries is ConstructBaseRunnerWithShareMap with the §5 builder entries
// the proposer-preferences runner is configured with; the other roles ignore them.
var ConstructBaseRunnerWithShareMapAndBuilderEntries = func(role types.RunnerRole, shareMap map[phase0.ValidatorIndex]*types.Share, builderEntries []ssv.BuilderEntry) (ssv.Runner, error) {
	return constructBaseRunner(role, shareMap, NewTestingBeaconNode(), builderEntries)
}

func constructBaseRunner(role types.RunnerRole, shareMap map[phase0.ValidatorIndex]*types.Share, beacon ssv.BeaconNode, builderEntries []ssv.BuilderEntry) (ssv.Runner, error) {

	var identifier types.MessageID
	var net *TestingNetwork
	var opSigner *types.OperatorSigner
	var valCheck qbft.ProposedValueCheckF
	var contr *qbft.Controller
	// Assigned once the runner exists; the committee value check reads the running duty through it.
	var valCheckRunner ssv.Runner
	km := NewTestingKeyManager()

	if len(shareMap) > 0 {
		// Get sample instance for share and key set
		var keySetInstance *TestKeySet
		var shareInstance *types.Share
		for _, share := range shareMap {
			keySetInstance = KeySetForShare(share)
			shareInstance = TestingShare(keySetInstance, share.ValidatorIndex)
			break
		}

		// Get list of shares' pub keys
		sharePubKeys := make([]types.ShareValidatorPK, 0)
		for _, share := range shareMap {
			sharePubKeys = append(sharePubKeys, share.SharePubKey)
		}

		// Identifier
		if role == types.RoleCommittee {
			committee := make([]uint64, 0)
			for _, op := range keySetInstance.Committee() {
				committee = append(committee, op.Signer)
			}
			committeeID := types.GetCommitteeID(committee)
			identifier = types.NewCommitteeMsgID(TestingSSVDomainType, committeeID, role)
		} else {
			identifier = types.NewValidatorMsgID(TestingSSVDomainType, types.ValidatorPK(TestingValidatorPubKey), role)
		}

		// Network
		net = NewTestingNetwork(1, keySetInstance.OperatorKeys[1])

		// Create CommitteeMember
		committeeMember := TestingCommitteeMember(keySetInstance)

		// Create OperatorSigner
		opSigner = NewOperatorSigner(keySetInstance, committeeMember.OperatorID)

		// Create ValueCheck
		switch role {
		case types.RoleCommittee:
			valCheck = committeeVoteValueCheckF(km, committeeDutySlotF(&valCheckRunner),
				sharePubKeys, TestBeaconVote.Source.Epoch, TestBeaconVote.Target.Epoch)
		case types.RoleProposer:
			valCheck = ssv.ProposerValueCheckF(km, types.BeaconTestNetwork,
				(types.ValidatorPK)(shareInstance.ValidatorPubKey), shareInstance.ValidatorIndex, shareInstance.SharePubKey,
				shareInstance.FeeRecipientAddress, runningDutySlotF(&valCheckRunner))
		case types.RoleAggregator:
			valCheck = ssv.AggregatorValueCheckF(km, types.BeaconTestNetwork,
				(types.ValidatorPK)(shareInstance.ValidatorPubKey), shareInstance.ValidatorIndex,
				runningDutySlotF(&valCheckRunner))
		case types.RoleSyncCommitteeContribution:
			valCheck = ssv.SyncCommitteeContributionValueCheckF(km, types.BeaconTestNetwork,
				(types.ValidatorPK)(shareInstance.ValidatorPubKey), shareInstance.ValidatorIndex)
		default:
			valCheck = nil
		}

		// Create qbft.Controller
		config := TestingConfig(keySetInstance)
		config.ValueCheckF = valCheck
		config.ProposerF = func(state *qbft.State, round qbft.Round) types.OperatorID {
			return 1
		}
		config.Network = net

		contr = qbft.NewController(identifier[:], committeeMember, config, opSigner)
	}

	var runner ssv.Runner
	var err error
	switch role {
	case types.RoleCommittee:
		runner, err = ssv.NewCommitteeRunner(
			types.BeaconTestNetwork,
			shareMap,
			contr,
			beacon,
			net,
			km,
			opSigner,
			valCheck,
		)
	case types.RoleProposer:
		runner, err = ssv.NewProposerRunner(
			types.BeaconTestNetwork,
			shareMap,
			contr,
			beacon,
			net,
			km,
			opSigner,
			valCheck,
			TestingHighestDecidedSlot,
		)
	case types.RoleVoluntaryExit:
		runner, err = ssv.NewVoluntaryExitRunner(
			types.BeaconTestNetwork,
			shareMap,
			beacon,
			net,
			km,
			opSigner,
		)
	case types.RolePTCAttester:
		runner, err = ssv.NewPTCAttesterRunner(
			types.BeaconTestNetwork,
			shareMap,
			beacon,
			net,
			km,
			opSigner,
		)
	case types.RoleProposerPreferences:
		runner, err = ssv.NewProposerPreferencesRunner(
			types.BeaconTestNetwork,
			shareMap,
			beacon,
			net,
			km,
			opSigner,
			0, nil, // gas limit and schedule: none
			builderEntries, // nil but for the construction vectors
		)
	case types.RoleAggregator:
		runner, err = ssv.NewAggregatorRunner(
			types.BeaconTestNetwork,
			shareMap,
			contr,
			beacon,
			net,
			km,
			opSigner,
			valCheck,
			TestingHighestDecidedSlot,
		)
	case types.RoleSyncCommitteeContribution:
		runner, err = ssv.NewSyncCommitteeAggregatorRunner(
			types.BeaconTestNetwork,
			shareMap,
			contr,
			beacon,
			net,
			km,
			opSigner,
			valCheck,
			TestingHighestDecidedSlot,
		)
	case UnknownDutyType:
		runner, err = ssv.NewCommitteeRunner(
			types.BeaconTestNetwork,
			shareMap,
			contr,
			beacon,
			net,
			km,
			opSigner,
			valCheck,
		)
		if runner != nil {
			runner.(*ssv.CommitteeRunner).BaseRunner.RunnerRoleType = UnknownDutyType
		}
	default:
		return nil, errors.New("unknown role type")
	}
	valCheckRunner = runner
	return runner, err
}

var baseRunner = func(role types.RunnerRole, keySet *TestKeySet) ssv.Runner {
	runner, err := ConstructBaseRunner(role, keySet)
	if err != nil {
		panic(err)
	}
	return runner
}

var ConstructBaseRunner = func(role types.RunnerRole, keySet *TestKeySet) (ssv.Runner, error) {
	return constructBaseRunnerFromKeySet(role, keySet, proposerPreferencesConfig{})
}

// constructBaseRunnerFromKeySet is ConstructBaseRunner with the config a proposer-preferences runner is built with.
func constructBaseRunnerFromKeySet(role types.RunnerRole, keySet *TestKeySet, preferencesConfig proposerPreferencesConfig) (ssv.Runner, error) {
	share := TestingShare(keySet, TestingValidatorIndex)
	km := NewTestingKeyManager()
	// Assigned once the runner exists; the committee value check reads the running duty through it.
	var valCheckRunner ssv.Runner
	// Identifier
	var identifier types.MessageID
	if role == types.RoleCommittee {
		committee := make([]uint64, 0)
		for _, op := range keySet.Committee() {
			committee = append(committee, op.Signer)
		}
		clusterID := types.GetCommitteeID(committee)
		identifier = types.NewCommitteeMsgID(TestingSSVDomainType, clusterID, role)
	} else {
		identifier = types.NewValidatorMsgID(TestingSSVDomainType, types.ValidatorPK(TestingValidatorPubKey), role)
	}

	// Network
	net := NewTestingNetwork(1, keySet.OperatorKeys[1])

	// Create CommitteeMember
	committeeMember := TestingCommitteeMember(keySet)

	// Create OperatorSigner
	opSigner := NewOperatorSigner(keySet, committeeMember.OperatorID)

	// Create ValueCheck
	var valCheck qbft.ProposedValueCheckF
	switch role {
	case types.RoleCommittee:
		valCheck = committeeVoteValueCheckF(km, committeeDutySlotF(&valCheckRunner),
			[]types.ShareValidatorPK{share.SharePubKey}, TestBeaconVote.Source.Epoch, TestBeaconVote.Target.Epoch)
	case types.RoleProposer:
		valCheck = ssv.ProposerValueCheckF(km, types.BeaconTestNetwork,
			(types.ValidatorPK)(TestingValidatorPubKey), TestingValidatorIndex, share.SharePubKey,
			share.FeeRecipientAddress, runningDutySlotF(&valCheckRunner))
	case types.RoleAggregator:
		valCheck = ssv.AggregatorValueCheckF(km, types.BeaconTestNetwork,
			(types.ValidatorPK)(TestingValidatorPubKey), TestingValidatorIndex, runningDutySlotF(&valCheckRunner))
	case types.RoleSyncCommitteeContribution:
		valCheck = ssv.SyncCommitteeContributionValueCheckF(km, types.BeaconTestNetwork,
			(types.ValidatorPK)(TestingValidatorPubKey), TestingValidatorIndex)
	default:
		valCheck = nil
	}

	// Create qbft.Controller
	config := TestingConfig(keySet)
	config.ValueCheckF = valCheck
	config.ProposerF = func(state *qbft.State, round qbft.Round) types.OperatorID {
		return 1
	}
	config.Network = net

	contr := qbft.NewController(identifier[:], committeeMember, config, opSigner)

	// Build share map
	shareMap := make(map[phase0.ValidatorIndex]*types.Share)
	shareMap[share.ValidatorIndex] = share

	var runner ssv.Runner
	var err error
	switch role {
	case types.RoleCommittee:
		runner, err = ssv.NewCommitteeRunner(
			types.BeaconTestNetwork,
			shareMap,
			contr,
			NewTestingBeaconNode(),
			net,
			km,
			opSigner,
			valCheck,
		)
	case types.RoleProposer:
		runner, err = ssv.NewProposerRunner(
			types.BeaconTestNetwork,
			shareMap,
			contr,
			NewTestingBeaconNode(),
			net,
			km,
			opSigner,
			valCheck,
			TestingHighestDecidedSlot,
		)
	case types.RoleVoluntaryExit:
		runner, err = ssv.NewVoluntaryExitRunner(
			types.BeaconTestNetwork,
			shareMap,
			NewTestingBeaconNode(),
			net,
			km,
			opSigner,
		)
	case types.RolePTCAttester:
		runner, err = ssv.NewPTCAttesterRunner(
			types.BeaconTestNetwork,
			shareMap,
			NewTestingBeaconNode(),
			net,
			km,
			opSigner,
		)
	case types.RoleProposerPreferences:
		runner, err = ssv.NewProposerPreferencesRunner(
			types.BeaconTestNetwork,
			shareMap,
			NewTestingBeaconNode(),
			net,
			km,
			opSigner,
			preferencesConfig.gasLimit,
			preferencesConfig.gasLimitSchedule,
			preferencesConfig.builderEntries,
		)
	case types.RoleAggregator:
		runner, err = ssv.NewAggregatorRunner(
			types.BeaconTestNetwork,
			shareMap,
			contr,
			NewTestingBeaconNode(),
			net,
			km,
			opSigner,
			valCheck,
			TestingHighestDecidedSlot,
		)
	case types.RoleSyncCommitteeContribution:
		runner, err = ssv.NewSyncCommitteeAggregatorRunner(
			types.BeaconTestNetwork,
			shareMap,
			contr,
			NewTestingBeaconNode(),
			net,
			km,
			opSigner,
			valCheck,
			TestingHighestDecidedSlot,
		)
	case UnknownDutyType:
		runner, err = ssv.NewCommitteeRunner(
			types.BeaconTestNetwork,
			shareMap,
			contr,
			NewTestingBeaconNode(),
			net,
			km,
			opSigner,
			valCheck,
		)
		if runner != nil {
			runner.(*ssv.CommitteeRunner).BaseRunner.RunnerRoleType = UnknownDutyType
		}
	default:
		return nil, errors.New("unknown role type")
	}
	valCheckRunner = runner
	return runner, err
}

// //////////////////////////////// For SSV Tests ////////////////////////////////////////////////////////////////
var SSVDecidingMsgsForHeight = func(consensusData *types.ValidatorConsensusData, msgIdentifier []byte, height qbft.Height, keySet *TestKeySet) []*types.SignedSSVMessage {
	byts, _ := consensusData.Encode()
	r, _ := qbft.HashDataRoot(byts)
	fullData, _ := consensusData.MarshalSSZ()

	return SSVDecidingMsgsForHeightWithRoot(r, fullData, msgIdentifier, height, keySet)
}

var SSVExpectedDecidingMsgsForHeight = func(consensusData *types.ValidatorConsensusData, msgIdentifier []byte, height qbft.Height, keySet *TestKeySet) []*types.SignedSSVMessage {
	byts, _ := consensusData.Encode()
	r, _ := qbft.HashDataRoot(byts)
	fullData, _ := consensusData.MarshalSSZ()

	return SSVExpectedDecidingMsgsForHeightWithRoot(r, fullData, msgIdentifier, height, keySet)
}

var SSVDecidingMsgsForHeightWithRoot = func(root [32]byte, fullData, msgIdentifier []byte, height qbft.Height, keySet *TestKeySet) []*types.SignedSSVMessage {
	msgs := make([]*types.SignedSSVMessage, 0)

	// proposal
	s := SignQBFTMsg(keySet.OperatorKeys[1], 1, &qbft.Message{
		MsgType:    qbft.ProposalMsgType,
		Height:     height,
		Round:      qbft.FirstRound,
		Identifier: msgIdentifier,
		Root:       root,
	})
	s.FullData = fullData
	msgs = append(msgs, s)

	// prepare
	for i := uint64(1); i <= keySet.Threshold; i++ {
		msgs = append(msgs, SignQBFTMsg(keySet.OperatorKeys[types.OperatorID(i)], types.OperatorID(i), &qbft.Message{
			MsgType:    qbft.PrepareMsgType,
			Height:     height,
			Round:      qbft.FirstRound,
			Identifier: msgIdentifier,
			Root:       root,
		}))
	}
	// commit
	for i := uint64(1); i <= keySet.Threshold; i++ {
		msgs = append(msgs, SignQBFTMsg(keySet.OperatorKeys[types.OperatorID(i)], types.OperatorID(i), &qbft.Message{
			MsgType:    qbft.CommitMsgType,
			Height:     height,
			Round:      qbft.FirstRound,
			Identifier: msgIdentifier,
			Root:       root,
		}))
	}
	return msgs
}

var SSVExpectedDecidingMsgsForHeightWithRoot = func(root [32]byte, fullData, msgIdentifier []byte, height qbft.Height, keySet *TestKeySet) []*types.SignedSSVMessage {
	msgs := make([]*types.SignedSSVMessage, 0)

	// proposal
	s := SignQBFTMsg(keySet.OperatorKeys[1], 1, &qbft.Message{
		MsgType:    qbft.ProposalMsgType,
		Height:     height,
		Round:      qbft.FirstRound,
		Identifier: msgIdentifier,
		Root:       root,
	})
	s.FullData = fullData
	msgs = append(msgs, s)

	// prepare
	for i := uint64(1); i <= keySet.Threshold; i++ {
		msgs = append(msgs, SignQBFTMsg(keySet.OperatorKeys[types.OperatorID(i)], types.OperatorID(i), &qbft.Message{
			MsgType:    qbft.PrepareMsgType,
			Height:     height,
			Round:      qbft.FirstRound,
			Identifier: msgIdentifier,
			Root:       root,
		}))
	}
	// commit
	for i := uint64(1); i <= keySet.Threshold; i++ {
		msgs = append(msgs, SignQBFTMsg(keySet.OperatorKeys[types.OperatorID(i)], types.OperatorID(i), &qbft.Message{
			MsgType:    qbft.CommitMsgType,
			Height:     height,
			Round:      qbft.FirstRound,
			Identifier: msgIdentifier,
			Root:       root,
		}))
	}
	return msgs
}

// //////////////////// For QBFT TESTS /////////////////////////////////////////////////////////////////////////
var DecidingMsgsForHeight = func(consensusData *types.ValidatorConsensusData, msgIdentifier []byte, height qbft.Height, keySet *TestKeySet) []*types.SignedSSVMessage {
	byts, _ := consensusData.Encode()
	r, _ := qbft.HashDataRoot(byts)
	fullData, _ := consensusData.MarshalSSZ()

	return DecidingMsgsForHeightWithRoot(r, fullData, msgIdentifier, height, keySet)
}

var ExpectedDecidingMsgsForHeight = func(consensusData *types.ValidatorConsensusData, msgIdentifier []byte, height qbft.Height, keySet *TestKeySet) []*types.SignedSSVMessage {
	byts, _ := consensusData.Encode()
	r, _ := qbft.HashDataRoot(byts)
	fullData, _ := consensusData.MarshalSSZ()

	return ExpectedDecidingMsgsForHeightWithRoot(r, fullData, msgIdentifier, height, keySet)
}

var DecidingMsgsForHeightWithRoot = func(root [32]byte, fullData, msgIdentifier []byte, height qbft.Height, keySet *TestKeySet) []*types.SignedSSVMessage {
	msgs := make([]*types.SignedSSVMessage, 0)

	for h := qbft.FirstHeight; h <= height; h++ {
		// proposal
		s := SignQBFTMsg(keySet.OperatorKeys[1], 1, &qbft.Message{
			MsgType:    qbft.ProposalMsgType,
			Height:     h,
			Round:      qbft.FirstRound,
			Identifier: msgIdentifier,
			Root:       root,
		})
		s.FullData = fullData
		msgs = append(msgs, s)

		// prepare
		for i := uint64(1); i <= keySet.Threshold; i++ {
			msgs = append(msgs, SignQBFTMsg(keySet.OperatorKeys[types.OperatorID(i)], types.OperatorID(i), &qbft.Message{
				MsgType:    qbft.PrepareMsgType,
				Height:     h,
				Round:      qbft.FirstRound,
				Identifier: msgIdentifier,
				Root:       root,
			}))
		}
		// commit
		for i := uint64(1); i <= keySet.Threshold; i++ {
			msgs = append(msgs, SignQBFTMsg(keySet.OperatorKeys[types.OperatorID(i)], types.OperatorID(i), &qbft.Message{
				MsgType:    qbft.CommitMsgType,
				Height:     h,
				Round:      qbft.FirstRound,
				Identifier: msgIdentifier,
				Root:       root,
			}))
		}
	}
	return msgs
}

var ExpectedDecidingMsgsForHeightWithRoot = func(root [32]byte, fullData, msgIdentifier []byte, height qbft.Height, keySet *TestKeySet) []*types.SignedSSVMessage {
	msgs := make([]*types.SignedSSVMessage, 0)

	for h := qbft.FirstHeight; h <= height; h++ {
		// proposal
		s := SignQBFTMsg(keySet.OperatorKeys[1], 1, &qbft.Message{
			MsgType:    qbft.ProposalMsgType,
			Height:     h,
			Round:      qbft.FirstRound,
			Identifier: msgIdentifier,
			Root:       root,
		})
		s.FullData = fullData
		msgs = append(msgs, s)

		// prepare
		for i := uint64(1); i <= keySet.Threshold; i++ {
			msgs = append(msgs, SignQBFTMsg(keySet.OperatorKeys[types.OperatorID(i)], types.OperatorID(i), &qbft.Message{
				MsgType:    qbft.PrepareMsgType,
				Height:     h,
				Round:      qbft.FirstRound,
				Identifier: msgIdentifier,
				Root:       root,
			}))
		}
		// commit
		for i := uint64(1); i <= keySet.Threshold; i++ {
			msgs = append(msgs, SignQBFTMsg(keySet.OperatorKeys[types.OperatorID(i)], types.OperatorID(i), &qbft.Message{
				MsgType:    qbft.CommitMsgType,
				Height:     h,
				Round:      qbft.FirstRound,
				Identifier: msgIdentifier,
				Root:       root,
			}))
		}
	}
	return msgs
}
