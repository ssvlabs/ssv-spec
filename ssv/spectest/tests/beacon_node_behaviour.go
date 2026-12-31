package tests

import (
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// BeaconNodeBehaviour configures non-default testing beacon node responses. It is part of the vector JSON, so an
// implementation running the vector configures its own beacon node mock the same way.
type BeaconNodeBehaviour struct {
	// ProducesExternalBid makes block production return a bare external-bid block and no envelope (SIP #94 §4).
	ProducesExternalBid bool `json:",omitempty"`
	// ProducesOtherSelfBuildBlock makes block production return a self-build block other than the one the vector's
	// messages decide, with its own envelope, so this operator is not the builder operator (SIP #94 §6).
	ProducesOtherSelfBuildBlock bool `json:",omitempty"`
	// FailBlockSubmit makes the block submit fail without recording the block (SIP #94 §6).
	FailBlockSubmit bool `json:",omitempty"`
	// FailAttestationSubmit and FailSyncMessageSubmit make the attestations submit and the sync committee messages
	// submit fail without recording anything.
	FailAttestationSubmit bool `json:",omitempty"`
	FailSyncMessageSubmit bool `json:",omitempty"`
	// FailContributionSubmitSubnets holds the subnets whose sync committee contribution the submit refuses,
	// without recording it.
	FailContributionSubmitSubnets []uint64 `json:",omitempty"`
	// WrongPayloadAttestationSlot makes the payload attestation data carry a slot other than the requested one
	// (SIP #94 §3).
	WrongPayloadAttestationSlot bool `json:",omitempty"`
	// FailProposerDutiesDependentRoot makes the proposer-duties dependent-root request fail (SIP #94 §5).
	FailProposerDutiesDependentRoot bool `json:",omitempty"`
	// AttestationDataIndex, when set, is the index of the attestation data the beacon node returns (SIP #94 §2);
	// unset keeps the default of 1.
	AttestationDataIndex *uint64 `json:",omitempty"`
	// PayloadNotPresent and BlobDataNotAvailable make the payload attestation data report payload_present = false
	// and blob_data_available = false (SIP #94 §3).
	PayloadNotPresent    bool `json:",omitempty"`
	BlobDataNotAvailable bool `json:",omitempty"`
	// SyncCommitteeSubnets, when set, holds the subnet of each sync committee index, by index; unset, an index's
	// subnet is the index itself.
	SyncCommitteeSubnets []uint64 `json:",omitempty"`
	// NamesElectra makes the aggregate and the sync committee contributions come with the Electra version, where
	// the default is Gloas. The value proposed for them is Gloas either way (SIP #94 §2).
	NamesElectra bool `json:",omitempty"`
}

// Apply configures bn; a nil behaviour leaves the defaults.
func (b *BeaconNodeBehaviour) Apply(bn *testingutils.TestingBeaconNode) {
	if b == nil {
		return
	}
	bn.SetProducesExternalBid(b.ProducesExternalBid)
	bn.SetProducesOtherSelfBuildBlock(b.ProducesOtherSelfBuildBlock)
	bn.SetFailBlockSubmit(b.FailBlockSubmit)
	bn.SetFailAttestationSubmit(b.FailAttestationSubmit)
	bn.SetFailSyncMessageSubmit(b.FailSyncMessageSubmit)
	bn.SetFailContributionSubmitSubnets(b.FailContributionSubmitSubnets)
	bn.SetWrongPayloadAttestationSlot(b.WrongPayloadAttestationSlot)
	bn.SetFailProposerDutiesDependentRoot(b.FailProposerDutiesDependentRoot)
	bn.SetAttestationDataIndex(b.AttestationDataIndex)
	bn.SetPayloadNotPresent(b.PayloadNotPresent)
	bn.SetBlobDataNotAvailable(b.BlobDataNotAvailable)
	bn.SetSyncCommitteeSubnets(b.SyncCommitteeSubnets)
	bn.SetNamesElectra(b.NamesElectra)
}
