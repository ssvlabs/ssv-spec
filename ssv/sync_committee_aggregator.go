package ssv

import (
	"bytes"
	"fmt"
	"slices"

	"github.com/attestantio/go-eth2-client/spec/altair"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
)

type SyncCommitteeAggregatorRunner struct {
	BaseRunner *BaseRunner

	beacon         BeaconNode
	network        Network
	signer         types.BeaconSigner
	operatorSigner *types.OperatorSigner
	valCheck       qbft.ProposedValueCheckF
	// submittedContributions holds the signing roots of the running duty's contributions that the beacon node
	// accepted.
	submittedContributions []phase0.Root
}

func NewSyncCommitteeAggregatorRunner(
	beaconNetwork types.BeaconNetwork,
	share map[phase0.ValidatorIndex]*types.Share,
	qbftController *qbft.Controller,
	beacon BeaconNode,
	network Network,
	signer types.BeaconSigner,
	operatorSigner *types.OperatorSigner,
	valCheck qbft.ProposedValueCheckF,
	highestDecidedSlot phase0.Slot,
) (Runner, error) {

	if len(share) != 1 {
		return nil, fmt.Errorf("must have one share")
	}
	if err := validateShareMap(share); err != nil {
		return nil, err
	}

	return &SyncCommitteeAggregatorRunner{
		BaseRunner: &BaseRunner{
			RunnerRoleType:     types.RoleSyncCommitteeContribution,
			BeaconNetwork:      beaconNetwork,
			Share:              share,
			QBFTController:     qbftController,
			highestDecidedSlot: highestDecidedSlot,
		},

		beacon:         beacon,
		network:        network,
		signer:         signer,
		operatorSigner: operatorSigner,
		valCheck:       valCheck,
	}, nil
}

func (r *SyncCommitteeAggregatorRunner) StartNewDuty(duty types.Duty, quorum uint64) error {
	return r.BaseRunner.baseStartNewDuty(r, duty, quorum)
}

// HasRunningDuty returns true if a duty is already running (StartNewDuty called and returned nil)
func (r *SyncCommitteeAggregatorRunner) HasRunningDuty() bool {
	return r.BaseRunner.hasRunningDuty()
}

func (r *SyncCommitteeAggregatorRunner) ProcessPreConsensus(signedMsg *types.PartialSignatureMessages) error {
	quorum, _, err := r.BaseRunner.basePreConsensusMsgProcessing(r, signedMsg)
	if err != nil {
		return errors.Wrap(err, "failed processing sync committee selection proof message")
	}

	// quorum returns true only once (first time quorum achieved)
	if !quorum {
		return nil
	}

	// The duty's subnets tell which selection proofs to take. The roots that this message brought to quorum do
	// not: they come in the message's order, and sync committee indices of one subnet share a root.
	selections, err := r.subnetSelections()
	if err != nil {
		return err
	}
	// Consensus runs once, for every subnet, so it waits for all of them: after a failed reconstruction a root
	// can return to quorum alone.
	for _, selection := range selections {
		if !r.GetState().PreConsensusContainer.HasQuorum(r.GetShare().ValidatorIndex, selection.root) {
			return nil
		}
	}

	// Reconstruct every subnet's selection proof before any is used. A subnet that an invalid partial signature
	// costs its quorum holds the duty back, and the others' invalid ones are dropped meanwhile.
	reconstructed := make([]phase0.BLSSignature, len(selections))
	var reconstructErr error
	for i, selection := range selections {
		reconstructed[i], err = r.BaseRunner.reconstructQuorumSig(r.GetState().PreConsensusContainer, selection.root, r.GetShare())
		if err != nil {
			reconstructErr = errors.Wrap(err, "got pre-consensus quorum but it has invalid signatures")
		}
	}
	if reconstructErr != nil {
		return reconstructErr
	}

	// collect selection proofs and subnets
	var (
		selectionProofs []phase0.BLSSignature
		subnets         []uint64
	)
	for i, selection := range selections {
		aggregator, err := r.GetBeaconNode().IsSyncCommitteeAggregator(reconstructed[i][:])
		if err != nil {
			return errors.Wrap(err, "could not check if sync committee aggregator")
		}
		if !aggregator {
			continue
		}

		selectionProofs = append(selectionProofs, reconstructed[i])
		subnets = append(subnets, selection.subnet)
	}
	if len(selectionProofs) == 0 {
		// there aren't any aggregators
		r.GetState().Finished = true
		return nil
	}

	duty := r.GetState().StartingDuty.(*types.ValidatorDuty)

	// fetch contributions
	contributions, _, err := r.GetBeaconNode().GetSyncCommitteeContribution(duty.DutySlot(), selectionProofs, subnets)
	if err != nil {
		return errors.Wrap(err, "could not get sync committee contribution")
	}
	byts, err := contributions.MarshalSSZ()
	if err != nil {
		return errors.Wrap(err, "could not marshal contributions")
	}

	// create consensus object. The Version is part of the decided value, so operators stamp it identically:
	// Gloas, as for the other duties (SIP #94 §2 and §4).
	input := &types.ValidatorConsensusData{
		Duty:    *duty,
		Version: gloas.DataVersionGloas,
		DataSSZ: byts,
	}

	if err := r.BaseRunner.decide(r, input.Duty.DutySlot(), input); err != nil {
		return errors.Wrap(err, "can't start new duty runner instance for duty")
	}
	return nil
}

func (r *SyncCommitteeAggregatorRunner) ProcessConsensus(signedMsg *types.SignedSSVMessage) error {
	decided, decidedValue, err := r.BaseRunner.baseConsensusMsgProcessing(r, signedMsg, &types.ValidatorConsensusData{})
	if err != nil {
		return errors.Wrap(err, "failed processing consensus message")
	}

	// Decided returns true only once so if it is true it must be for the current running instance
	if !decided {
		return nil
	}

	cd := decidedValue.(*types.ValidatorConsensusData)
	contributions, err := cd.GetSyncCommitteeContributions()
	if err != nil {
		return errors.Wrap(err, "could not get contributions")
	}

	// specific duty sig
	msgs := make([]*types.PartialSignatureMessage, 0)
	for _, c := range contributions {
		contribAndProof, _, err := r.generateContributionAndProof(c.Contribution, c.SelectionProofSig)
		if err != nil {
			return errors.Wrap(err, "could not generate contribution and proof")
		}

		signed, err := r.BaseRunner.signBeaconObject(r, r.BaseRunner.State.StartingDuty.(*types.ValidatorDuty), contribAndProof,
			cd.Duty.Slot,
			types.DomainContributionAndProof)
		if err != nil {
			return errors.Wrap(err, "failed to sign contribution and proof")
		}

		msgs = append(msgs, signed)
	}
	postConsensusMsg := &types.PartialSignatureMessages{
		Type:     types.PostConsensusPartialSig,
		Slot:     cd.Duty.Slot,
		Messages: msgs,
	}

	msgID := types.NewValidatorMsgID(r.GetShare().DomainType, r.GetShare().ValidatorPubKey, r.BaseRunner.RunnerRoleType)

	encodedMsg, err := postConsensusMsg.Encode()
	if err != nil {
		return err
	}

	ssvMsg := &types.SSVMessage{
		MsgType: types.SSVPartialSignatureMsgType,
		MsgID:   msgID,
		Data:    encodedMsg,
	}

	sig, err := r.operatorSigner.SignSSVMessage(ssvMsg)
	if err != nil {
		return errors.Wrap(err, "could not sign SSVMessage")
	}

	msgToBroadcast := &types.SignedSSVMessage{
		Signatures:  [][]byte{sig},
		OperatorIDs: []types.OperatorID{r.operatorSigner.GetOperatorID()},
		SSVMessage:  ssvMsg,
	}

	if err := r.GetNetwork().Broadcast(msgToBroadcast.SSVMessage.GetID(), msgToBroadcast); err != nil {
		return errors.Wrap(err, "can't broadcast partial post consensus sig")
	}
	return nil
}

func (r *SyncCommitteeAggregatorRunner) ProcessPostConsensus(signedMsg *types.PartialSignatureMessages) error {
	quorum, roots, err := r.BaseRunner.basePostConsensusMsgProcessing(r, signedMsg)
	if err != nil {
		return errors.Wrap(err, "failed processing post consensus message")
	}

	if !quorum {
		return nil
	}

	// get contributions
	validatorConsensusData := &types.ValidatorConsensusData{}
	err = validatorConsensusData.Decode(r.GetState().DecidedValue)
	if err != nil {
		return errors.Wrap(err, "could not create consensus data")
	}
	contributions, err := validatorConsensusData.GetSyncCommitteeContributions()
	if err != nil {
		return errors.Wrap(err, "could not get contributions")
	}

	contribAndProofs := make([]*altair.ContributionAndProof, len(contributions))
	contribAndProofRoots := make([]phase0.Root, len(contributions))
	for i, contribution := range contributions {
		contribAndProofs[i], contribAndProofRoots[i], err = r.generateContributionAndProof(contribution.Contribution, contribution.SelectionProofSig)
		if err != nil {
			return errors.Wrap(err, "could not generate contribution and proof")
		}
	}

	// Each contribution is submitted when its root gets a quorum of valid signatures, whatever becomes of the
	// others: a root that an invalid one costs its quorum returns to it alone, on a later message, and a
	// contribution that the beacon node refuses does not hold back the next one.
	var reconstructErr, submitErr error
	for _, root := range roots {
		specSig, err := r.BaseRunner.reconstructQuorumSig(r.GetState().PostConsensusContainer, root, r.GetShare())
		if err != nil {
			reconstructErr = errors.Wrap(err, "got post-consensus quorum but it has invalid signatures")
			continue
		}

		for i, contribAndProofRoot := range contribAndProofRoots {
			// match the right contrib and proof root to signed root
			if !bytes.Equal(root[:], contribAndProofRoot[:]) {
				continue // not the correct root
			}

			signedContribAndProof := &altair.SignedContributionAndProof{
				Message:   contribAndProofs[i],
				Signature: specSig,
			}

			if err := r.GetBeaconNode().SubmitSignedContributionAndProof(signedContribAndProof); err != nil {
				submitErr = types.WrapError(types.SyncCommitteeContributionSubmitFailedErrorCode,
					errors.Wrap(err, "could not submit to Beacon chain reconstructed contribution and proof"))
			} else {
				r.submittedContributions = append(r.submittedContributions, contribAndProofRoot)
			}
			break
		}
	}
	// A failed submit's error is returned ahead of an invalid signature's, as in the committee runner.
	if submitErr != nil {
		return submitErr
	}
	if reconstructErr != nil {
		return reconstructErr
	}

	// The duty is finished once every contribution is submitted. A quorum does not show that: the beacon node
	// may have refused the contribution, which is not submitted again.
	for _, contribAndProofRoot := range contribAndProofRoots {
		if !slices.Contains(r.submittedContributions, contribAndProofRoot) {
			return nil
		}
	}
	r.GetState().Finished = true
	return nil
}

func (r *SyncCommitteeAggregatorRunner) generateContributionAndProof(contrib altair.SyncCommitteeContribution, proof phase0.BLSSignature) (*altair.ContributionAndProof, phase0.Root, error) {
	contribAndProof := &altair.ContributionAndProof{
		AggregatorIndex: r.GetState().StartingDuty.(*types.ValidatorDuty).ValidatorIndex,
		Contribution:    &contrib,
		SelectionProof:  proof,
	}

	epoch := r.BaseRunner.BeaconNetwork.EstimatedEpochAtSlot(r.GetState().StartingDuty.DutySlot())
	dContribAndProof, err := r.GetBeaconNode().DomainData(epoch, types.DomainContributionAndProof)
	if err != nil {
		return nil, phase0.Root{}, errors.Wrap(err, "could not get domain data")
	}
	contribAndProofRoot, err := types.ComputeETHSigningRoot(contribAndProof, dContribAndProof)
	if err != nil {
		return nil, phase0.Root{}, errors.Wrap(err, "could not compute signing root")
	}
	return contribAndProof, contribAndProofRoot, nil
}

// subnetSelection is a subnet of the running duty, and the signing root of its selection proof.
type subnetSelection struct {
	subnet uint64
	root   [32]byte
}

// subnetSelections returns the running duty's subnets, each once and in the order of the duty's sync committee
// indices.
func (r *SyncCommitteeAggregatorRunner) subnetSelections() ([]subnetSelection, error) {
	duty := r.GetState().StartingDuty.(*types.ValidatorDuty)
	epoch := r.BaseRunner.BeaconNetwork.EstimatedEpochAtSlot(duty.DutySlot())
	domain, err := r.GetBeaconNode().DomainData(epoch, types.DomainSyncCommitteeSelectionProof)
	if err != nil {
		return nil, errors.Wrap(err, "could not get domain data")
	}

	selections := make([]subnetSelection, 0, len(duty.ValidatorSyncCommitteeIndices))
	seen := make(map[uint64]struct{}, len(duty.ValidatorSyncCommitteeIndices))
	for _, index := range duty.ValidatorSyncCommitteeIndices {
		subnet, err := r.GetBeaconNode().SyncCommitteeSubnetID(phase0.CommitteeIndex(index))
		if err != nil {
			return nil, errors.Wrap(err, "could not get sync committee subnet ID")
		}
		if _, ok := seen[subnet]; ok {
			continue
		}
		seen[subnet] = struct{}{}

		root, err := types.ComputeETHSigningRoot(&altair.SyncAggregatorSelectionData{
			Slot:              duty.DutySlot(),
			SubcommitteeIndex: subnet,
		}, domain)
		if err != nil {
			return nil, errors.Wrap(err, "could not compute signing root")
		}
		selections = append(selections, subnetSelection{subnet: subnet, root: root})
	}
	return selections, nil
}

func (r *SyncCommitteeAggregatorRunner) expectedPreConsensusRootsAndDomain() ([]types.HashRoot, phase0.DomainType, error) {
	sszIndexes := make([]types.HashRoot, 0)
	for _, index := range r.GetState().StartingDuty.(*types.ValidatorDuty).ValidatorSyncCommitteeIndices {
		subnet, err := r.GetBeaconNode().SyncCommitteeSubnetID(phase0.CommitteeIndex(index))
		if err != nil {
			return nil, types.DomainError, errors.Wrap(err, "could not get sync committee subnet ID")
		}
		data := &altair.SyncAggregatorSelectionData{
			Slot:              r.GetState().StartingDuty.DutySlot(),
			SubcommitteeIndex: subnet,
		}
		sszIndexes = append(sszIndexes, data)
	}
	return sszIndexes, types.DomainSyncCommitteeSelectionProof, nil
}

// expectedPostConsensusSigningRoots an INTERNAL function, returns the expected post-consensus roots to sign
func (r *SyncCommitteeAggregatorRunner) expectedPostConsensusSigningRoots() ([]PostConsensusSigningRoot, error) {
	// get contributions
	validatorConsensusData := &types.ValidatorConsensusData{}
	err := validatorConsensusData.Decode(r.GetState().DecidedValue)
	if err != nil {
		return nil, errors.Wrap(err, "could not create consensus data")
	}
	contributions, err := validatorConsensusData.GetSyncCommitteeContributions()
	if err != nil {
		return nil, errors.Wrap(err, "could not get contributions")
	}

	ret := make([]types.HashRoot, 0)
	for _, contrib := range contributions {
		contribAndProof, _, err := r.generateContributionAndProof(contrib.Contribution, contrib.SelectionProofSig)
		if err != nil {
			return nil, errors.Wrap(err, "could not generate contribution and proof")
		}
		ret = append(ret, contribAndProof)
	}
	return r.BaseRunner.expectedSigningRoots(r, ret, types.DomainContributionAndProof)
}

// executeDuty steps:
// 1) sign a partial contribution proof (for each subcommittee index) and wait for 2f+1 partial sigs from peers
// 2) Reconstruct contribution proofs, check IsSyncCommitteeAggregator and start consensus on duty + contribution data
// 3) Once consensus decides, sign partial contribution data (for each subcommittee) and broadcast
// 4) collect 2f+1 partial sigs, reconstruct and broadcast valid SignedContributionAndProof (for each subcommittee) sig to the BN
func (r *SyncCommitteeAggregatorRunner) executeDuty(duty types.Duty) error {
	// a new duty has nothing submitted
	r.submittedContributions = nil

	// sign selection proofs
	msgs := &types.PartialSignatureMessages{
		Type:     types.ContributionProofs,
		Slot:     duty.DutySlot(),
		Messages: []*types.PartialSignatureMessage{},
	}
	for _, index := range r.GetState().StartingDuty.(*types.ValidatorDuty).ValidatorSyncCommitteeIndices {
		subnet, err := r.GetBeaconNode().SyncCommitteeSubnetID(phase0.CommitteeIndex(index))
		if err != nil {
			return errors.Wrap(err, "could not get sync committee subnet ID")
		}
		data := &altair.SyncAggregatorSelectionData{
			Slot:              duty.DutySlot(),
			SubcommitteeIndex: subnet,
		}
		msg, err := r.BaseRunner.signBeaconObject(r, duty.(*types.ValidatorDuty), data, duty.DutySlot(),
			types.DomainSyncCommitteeSelectionProof)
		if err != nil {
			return errors.Wrap(err, "could not sign sync committee selection proof")
		}

		msgs.Messages = append(msgs.Messages, msg)
	}

	msgID := types.NewValidatorMsgID(r.GetShare().DomainType, r.GetShare().ValidatorPubKey, r.BaseRunner.RunnerRoleType)

	encodedMsg, err := msgs.Encode()
	if err != nil {
		return err
	}

	ssvMsg := &types.SSVMessage{
		MsgType: types.SSVPartialSignatureMsgType,
		MsgID:   msgID,
		Data:    encodedMsg,
	}

	sig, err := r.operatorSigner.SignSSVMessage(ssvMsg)
	if err != nil {
		return errors.Wrap(err, "could not sign SSVMessage")
	}

	msgToBroadcast := &types.SignedSSVMessage{
		Signatures:  [][]byte{sig},
		OperatorIDs: []types.OperatorID{r.operatorSigner.GetOperatorID()},
		SSVMessage:  ssvMsg,
	}

	if err := r.GetNetwork().Broadcast(msgToBroadcast.SSVMessage.GetID(), msgToBroadcast); err != nil {
		return errors.Wrap(err, "can't broadcast partial contribution proof sig")
	}
	return nil
}

func (r *SyncCommitteeAggregatorRunner) GetBaseRunner() *BaseRunner {
	return r.BaseRunner
}

func (r *SyncCommitteeAggregatorRunner) GetNetwork() Network {
	return r.network
}

func (r *SyncCommitteeAggregatorRunner) GetBeaconNode() BeaconNode {
	return r.beacon
}

func (r *SyncCommitteeAggregatorRunner) GetShare() *types.Share {
	// there is only one share
	for _, share := range r.BaseRunner.Share {
		return share
	}
	return nil
}

func (r *SyncCommitteeAggregatorRunner) GetState() *State {
	return r.BaseRunner.State
}

func (r *SyncCommitteeAggregatorRunner) GetValCheckF() qbft.ProposedValueCheckF {
	return r.valCheck
}

func (r *SyncCommitteeAggregatorRunner) GetSigner() types.BeaconSigner {
	return r.signer
}

func (r *SyncCommitteeAggregatorRunner) GetOperatorSigner() *types.OperatorSigner {
	return r.operatorSigner
}
