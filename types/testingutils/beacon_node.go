package testingutils

import (
	"encoding/hex"
	"fmt"
	"slices"

	"github.com/attestantio/go-eth2-client/spec"
	"github.com/attestantio/go-eth2-client/spec/altair"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	ssz "github.com/ferranbt/fastssz"

	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
)

// ==================================================
// Testing Beacon Node
// ==================================================

type TestingBeaconNode struct {
	BroadcastedRoots             []phase0.Root
	syncCommitteeAggregatorRoots map[string]bool
	// syncCommitteeSubnets, when set, holds the subnet of each sync committee index.
	syncCommitteeSubnets []uint64
	// namesElectra makes the aggregate and the contributions come with the Electra version, not Gloas (SIP #94 §2).
	namesElectra bool
	// producesExternalBid makes GetBeaconBlock return a bare external-bid block and no envelope (SIP #94 §4).
	producesExternalBid bool
	// producesOtherSelfBuildBlock makes GetBeaconBlock return a self-build block other than the fixture's, with
	// its own envelope: the produce of an operator that is not the builder operator (SIP #94 §6).
	producesOtherSelfBuildBlock bool
	// wrongPayloadAttestationSlot makes GetPayloadAttestationData answer for another slot (SIP #94 §3).
	wrongPayloadAttestationSlot bool
	// failBlockSubmit makes SubmitBeaconBlock fail without recording the block (SIP #94 §6 reveal-on-attempt).
	failBlockSubmit bool
	// failAttestationSubmit and failSyncMessageSubmit make SubmitAttestations and SubmitSyncMessages fail without
	// recording anything.
	failAttestationSubmit bool
	failSyncMessageSubmit bool
	// failContributionSubmitSubnets holds the subnets whose contribution SubmitSignedContributionAndProof refuses,
	// without recording it.
	failContributionSubmitSubnets []uint64
	// failProposerDutiesDependentRoot makes ProposerDutiesDependentRoot fail (SIP #94 §5).
	failProposerDutiesDependentRoot bool
	// attestationDataIndex, when set, is the index GetAttestationData returns in place of the fixture's (SIP #94
	// §2: the payload-status index).
	attestationDataIndex *uint64
	// payloadNotPresent and blobDataNotAvailable make GetPayloadAttestationData report payload_present = false and
	// blob_data_available = false (SIP #94 §3).
	payloadNotPresent    bool
	blobDataNotAvailable bool
}

func NewTestingBeaconNode() *TestingBeaconNode {
	return &TestingBeaconNode{
		BroadcastedRoots: []phase0.Root{},
	}
}

// SetSyncCommitteeAggregatorRootHexes FOR TESTING ONLY!! sets which sync committee aggregator roots will return true for aggregator
func (bn *TestingBeaconNode) SetSyncCommitteeAggregatorRootHexes(roots map[string]bool) {
	bn.syncCommitteeAggregatorRoots = roots
}

// SetSyncCommitteeSubnets FOR TESTING ONLY!! sets syncCommitteeSubnets
func (bn *TestingBeaconNode) SetSyncCommitteeSubnets(subnets []uint64) {
	bn.syncCommitteeSubnets = subnets
}

// SetNamesElectra FOR TESTING ONLY!! sets namesElectra
func (bn *TestingBeaconNode) SetNamesElectra(v bool) {
	bn.namesElectra = v
}

// SetProducesExternalBid FOR TESTING ONLY!! sets producesExternalBid
func (bn *TestingBeaconNode) SetProducesExternalBid(v bool) {
	bn.producesExternalBid = v
}

// SetProducesOtherSelfBuildBlock FOR TESTING ONLY!! sets producesOtherSelfBuildBlock
func (bn *TestingBeaconNode) SetProducesOtherSelfBuildBlock(v bool) {
	bn.producesOtherSelfBuildBlock = v
}

// SetWrongPayloadAttestationSlot FOR TESTING ONLY!! sets wrongPayloadAttestationSlot
func (bn *TestingBeaconNode) SetWrongPayloadAttestationSlot(v bool) {
	bn.wrongPayloadAttestationSlot = v
}

// SetFailBlockSubmit FOR TESTING ONLY!! sets failBlockSubmit
func (bn *TestingBeaconNode) SetFailBlockSubmit(v bool) {
	bn.failBlockSubmit = v
}

// SetFailAttestationSubmit FOR TESTING ONLY!! sets failAttestationSubmit
func (bn *TestingBeaconNode) SetFailAttestationSubmit(v bool) {
	bn.failAttestationSubmit = v
}

// SetFailSyncMessageSubmit FOR TESTING ONLY!! sets failSyncMessageSubmit
func (bn *TestingBeaconNode) SetFailSyncMessageSubmit(v bool) {
	bn.failSyncMessageSubmit = v
}

// SetFailContributionSubmitSubnets FOR TESTING ONLY!! sets failContributionSubmitSubnets
func (bn *TestingBeaconNode) SetFailContributionSubmitSubnets(subnets []uint64) {
	bn.failContributionSubmitSubnets = subnets
}

// SetFailProposerDutiesDependentRoot FOR TESTING ONLY!! sets failProposerDutiesDependentRoot
func (bn *TestingBeaconNode) SetFailProposerDutiesDependentRoot(v bool) {
	bn.failProposerDutiesDependentRoot = v
}

// SetAttestationDataIndex FOR TESTING ONLY!! sets the index GetAttestationData returns; nil keeps the fixture's
func (bn *TestingBeaconNode) SetAttestationDataIndex(index *uint64) {
	bn.attestationDataIndex = index
}

// SetPayloadNotPresent FOR TESTING ONLY!! sets payloadNotPresent
func (bn *TestingBeaconNode) SetPayloadNotPresent(v bool) {
	bn.payloadNotPresent = v
}

// SetBlobDataNotAvailable FOR TESTING ONLY!! sets blobDataNotAvailable
func (bn *TestingBeaconNode) SetBlobDataNotAvailable(v bool) {
	bn.blobDataNotAvailable = v
}

// GetBeaconNetwork returns the beacon network the node is on
func (bn *TestingBeaconNode) GetBeaconNetwork() types.BeaconNetwork {
	return types.BeaconTestNetwork
}

// GetAttestationData returns attestation data by the given slot and committee index
func (bn *TestingBeaconNode) GetAttestationData(slot phase0.Slot) (*phase0.AttestationData, spec.DataVersion, error) {
	data := *TestingAttestationData(gloas.DataVersionGloas)
	data.Slot = slot
	if bn.attestationDataIndex != nil {
		data.Index = phase0.CommitteeIndex(*bn.attestationDataIndex)
	}
	return &data, gloas.DataVersionGloas, nil
}

// SubmitAttestations submit attestations to the node
// Note: The test is concerned with what should be sent on the wire. Thus, attestations are converted into a
// SingleAttestation object as in the Ethereum spec.
func (bn *TestingBeaconNode) SubmitAttestations(attestations []*spec.VersionedAttestation) error {
	if bn.failAttestationSubmit {
		return fmt.Errorf("forced attestation submit failure")
	}
	for _, att := range attestations {
		if att.Version != gloas.DataVersionGloas {
			panic("unsupported version")
		}
		singleAttestation, err := att.Gloas.ToSingleAttestation(att.ValidatorIndex)
		if err != nil {
			panic(err)
		}
		root, _ := singleAttestation.HashTreeRoot()
		bn.BroadcastedRoots = append(bn.BroadcastedRoots, root)
	}
	return nil
}

// SubmitVoluntaryExit submit the VoluntaryExit object to the node
func (bn *TestingBeaconNode) SubmitVoluntaryExit(voluntaryExit *phase0.SignedVoluntaryExit) error {
	r, _ := voluntaryExit.HashTreeRoot()
	bn.BroadcastedRoots = append(bn.BroadcastedRoots, r)
	return nil
}

// GetBeaconBlock returns the self-build fixture block for the slot plus the blinded envelope derived from it, so
// this operator is the builder operator; under SetProducesExternalBid, a bare external-bid block and no envelope;
// under SetProducesOtherSelfBuildBlock, another self-build block and its envelope (SIP #94 §4/§6).
func (bn *TestingBeaconNode) GetBeaconBlock(slot phase0.Slot, graffiti, randao []byte) (*gloas.BeaconBlock, *gloas.BlindedExecutionPayloadEnvelope, error) {
	if bn.producesExternalBid {
		// External bid win: a bare block and no envelope, so the decided value carries a zero payload_root.
		return gloas.TestingBeaconBlockExternalBuild(slot, TestingFeeRecipient), nil, nil
	}
	if bn.producesOtherSelfBuildBlock {
		// A self-build other than the fixture's: once the fixture block is decided, this operator's own envelope
		// is for a different block.
		block := TestingOtherSelfBuildBeaconBlock(slot)
		return block, testingBlindedExecutionPayloadEnvelopeFor(block), nil
	}
	return gloas.TestingBeaconBlock(slot), TestingBlindedExecutionPayloadEnvelope(slot), nil
}

// SubmitBeaconBlock records the signed block's root.
func (bn *TestingBeaconNode) SubmitBeaconBlock(block *gloas.BeaconBlock, sig phase0.BLSSignature) error {
	if bn.failBlockSubmit {
		return fmt.Errorf("forced block submit failure")
	}
	sb := &gloas.SignedBeaconBlock{
		Message:   block,
		Signature: sig,
	}
	r, err := sb.HashTreeRoot()
	if err != nil {
		return err
	}
	bn.BroadcastedRoots = append(bn.BroadcastedRoots, r)
	return nil
}

// SubmitExecutionPayloadEnvelope records the root of the published §6 reveal with its signature
// (signedEnvelopeRoot), as SubmitBeaconBlock does for the block.
func (bn *TestingBeaconNode) SubmitExecutionPayloadEnvelope(envelope *gloas.BlindedExecutionPayloadEnvelope, signature phase0.BLSSignature) error {
	r, err := signedEnvelopeRoot(envelope, signature)
	if err != nil {
		return err
	}
	bn.BroadcastedRoots = append(bn.BroadcastedRoots, r)
	return nil
}

// signedEnvelopeRoot is hash_tree_root(SignedExecutionPayloadEnvelope{message, signature}) for the full
// envelope a blinded one stands for: the two hash to the same root (SIP #94 §6), so the signed containers do too.
func signedEnvelopeRoot(envelope *gloas.BlindedExecutionPayloadEnvelope, signature phase0.BLSSignature) (phase0.Root, error) {
	messageRoot, err := envelope.HashTreeRoot()
	if err != nil {
		return phase0.Root{}, err
	}
	hh := ssz.NewHasher()
	indx := hh.Index()
	hh.PutBytes(messageRoot[:])
	hh.PutBytes(signature[:])
	hh.Merkleize(indx)
	return hh.HashRoot()
}

// SubmitAggregateSelectionProof returns the testing AggregateAndProof, for the slot and the aggregator asked for
func (bn *TestingBeaconNode) SubmitAggregateSelectionProof(slot phase0.Slot, committeeIndex phase0.CommitteeIndex, committeeLength uint64, index phase0.ValidatorIndex, slotSig []byte) (ssz.Marshaler, spec.DataVersion, error) {
	aggregateAndProof := TestingGloasAggregateAndProofV(index, gloas.DataVersionGloas)
	aggregateAndProof.Aggregate.Data.Slot = slot
	return aggregateAndProof, bn.aggregationVersion(), nil
}

// aggregationVersion is the version that comes with an aggregate and with contributions.
func (bn *TestingBeaconNode) aggregationVersion() spec.DataVersion {
	if bn.namesElectra {
		return spec.DataVersionElectra
	}
	return gloas.DataVersionGloas
}

// SubmitSignedAggregateSelectionProof broadcasts a signed aggregator msg
func (bn *TestingBeaconNode) SubmitSignedAggregateSelectionProof(msg *spec.VersionedSignedAggregateAndProof) error {
	if msg.Version != gloas.DataVersionGloas {
		panic("unsupported version")
	}
	root, _ := msg.Gloas.HashTreeRoot()
	bn.BroadcastedRoots = append(bn.BroadcastedRoots, root)
	return nil
}

// GetSyncMessageBlockRoot returns beacon block root for sync committee
func (bn *TestingBeaconNode) GetSyncMessageBlockRoot(slot phase0.Slot) (phase0.Root, spec.DataVersion, error) {
	return TestingSyncCommitteeBlockRoot, gloas.DataVersionGloas, nil
}

// SubmitSyncMessages submits signed sync committee messages
func (bn *TestingBeaconNode) SubmitSyncMessages(msgs []*altair.SyncCommitteeMessage) error {
	if bn.failSyncMessageSubmit {
		return fmt.Errorf("forced sync committee message submit failure")
	}
	for _, msg := range msgs {
		r, _ := msg.HashTreeRoot()
		bn.BroadcastedRoots = append(bn.BroadcastedRoots, r)
	}
	return nil
}

// IsSyncCommitteeAggregator returns tru if aggregator
func (bn *TestingBeaconNode) IsSyncCommitteeAggregator(proof []byte) (bool, error) {
	if len(bn.syncCommitteeAggregatorRoots) != 0 {
		if val, found := bn.syncCommitteeAggregatorRoots[hex.EncodeToString(proof)]; found {
			return val, nil
		}
		return false, nil
	}
	return true, nil
}

// SyncCommitteeSubnetID returns the subnet of a sync committee index: the index itself, unless
// SetSyncCommitteeSubnets gave the indices other subnets
func (bn *TestingBeaconNode) SyncCommitteeSubnetID(index phase0.CommitteeIndex) (uint64, error) {
	if int(index) < len(bn.syncCommitteeSubnets) {
		return bn.syncCommitteeSubnets[index], nil
	}
	return uint64(index), nil
}

// GetSyncCommitteeContribution returns a testing contribution of the slot for each subnet asked for, with the
// selection proof given for it
func (bn *TestingBeaconNode) GetSyncCommitteeContribution(slot phase0.Slot, selectionProofs []phase0.BLSSignature, subnetIDs []uint64) (ssz.Marshaler, spec.DataVersion, error) {
	if len(selectionProofs) != len(subnetIDs) {
		return nil, 0, fmt.Errorf("%d selection proofs for %d subnets", len(selectionProofs), len(subnetIDs))
	}
	contributions := make(types.Contributions, 0, len(subnetIDs))
	for i, subnet := range subnetIDs {
		contributions = append(contributions, TestingContribution(slot, subnet, selectionProofs[i]))
	}
	return &contributions, bn.aggregationVersion(), nil
}

// SubmitSignedContributionAndProof broadcasts to the network
func (bn *TestingBeaconNode) SubmitSignedContributionAndProof(contribution *altair.SignedContributionAndProof) error {
	if slices.Contains(bn.failContributionSubmitSubnets, contribution.Message.Contribution.SubcommitteeIndex) {
		return fmt.Errorf("forced contribution submit failure")
	}
	r, _ := contribution.HashTreeRoot()
	bn.BroadcastedRoots = append(bn.BroadcastedRoots, r)
	return nil
}

// DomainData returns the signing domain for the epoch's fork version (TestingForkVersion). The
// application-namespace domains are the exception: they are chain-independent, so they take the genesis fork
// version and a zero genesis validators root whatever the epoch (see ssv.DomainCalls).
func (bn *TestingBeaconNode) DomainData(epoch phase0.Epoch, domain phase0.DomainType) (phase0.Domain, error) {
	if domain == types.DomainApplicationBuilder || domain == types.DomainBuilderRequestAuth {
		return types.ComputeETHDomain(domain, types.GenesisForkVersion, phase0.Root{})
	}
	return types.ComputeETHDomain(domain, TestingForkVersion(epoch), types.GenesisValidatorsRoot)
}
