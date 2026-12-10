package types

import (
	"encoding/json"
	"fmt"

	"github.com/attestantio/go-eth2-client/spec"
	"github.com/attestantio/go-eth2-client/spec/altair"
	eth2gloas "github.com/attestantio/go-eth2-client/spec/gloas"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	ssz "github.com/ferranbt/fastssz"

	"github.com/ssvlabs/ssv-spec/types/gloas"
)

type Contribution struct {
	SelectionProofSig [96]byte `ssz-size:"96"`
	Contribution      altair.SyncCommitteeContribution
}

// Contributions --
type Contributions []*Contribution

// UnmarshalSSZ --
func (c *Contributions) UnmarshalSSZ(buf []byte) error {
	num, err := ssz.DecodeDynamicLength(buf, 13)
	if err != nil {
		return err
	}
	*c = make(Contributions, num)

	return ssz.UnmarshalDynamic(buf, num, func(indx int, buf []byte) (err error) {
		if (*c)[indx] == nil {
			(*c)[indx] = new(Contribution)
		}
		if err = (*c)[indx].UnmarshalSSZ(buf); err != nil {
			return err
		}
		return nil
	})
}

// MarshalSSZTo --
func (c *Contributions) MarshalSSZTo(buf []byte) (dst []byte, err error) {
	dst = buf
	if size := len(*c); size > 13 {
		return nil, ssz.ErrListTooBigFn("ValidatorConsensusData.SyncCommitteeContribution", size, 13)
	}

	offset := 4 * len(*c)
	for ii := 0; ii < len(*c); ii++ {
		dst = ssz.WriteOffset(dst, offset)
		offset += (*c)[ii].SizeSSZ()
	}

	for ii := 0; ii < len(*c); ii++ {
		if dst, err = (*c)[ii].MarshalSSZTo(dst); err != nil {
			return
		}
	}
	return dst, nil
}

// MarshalSSZ --
func (c *Contributions) MarshalSSZ() ([]byte, error) {
	return ssz.MarshalSSZ(c)
}

// SizeSSZ returns the size of the serialized object.
func (c Contributions) SizeSSZ() int {
	size := 0
	for _, elem := range c {
		size += 4
		size += elem.SizeSSZ()
	}
	return size
}

// BeaconVote is the value the CommitteeRunner agrees on (SIP #94 §2): the head block root, the FFG checkpoints,
// and the BN-supplied AttestationData.Index (120-byte SSZ). The index is the fork-choice payload status (0 =
// EMPTY, 1 = FULL; 0 for a same-slot attestation) and part of the signed attestation root, so it travels
// through consensus.
type BeaconVote struct {
	BlockRoot            phase0.Root `ssz-size:"32"`
	Source               *phase0.Checkpoint
	Target               *phase0.Checkpoint
	AttestationDataIndex phase0.CommitteeIndex // copied from AttestationData.Index (0 or 1)
}

// Encode the BeaconVote object
func (b *BeaconVote) Encode() ([]byte, error) {
	return b.MarshalSSZ()
}

// Decode the BeaconVote object
func (b *BeaconVote) Decode(data []byte) error {
	return b.UnmarshalSSZ(data)
}

// Validate checks the following rules:
//   - Source and Target checkpoints must be non-nil
//   - AttestationDataIndex must be 0 or 1 (the payload status; SIP #94 §2)
//   - Source.Epoch must be strictly less than Target.Epoch
func (b *BeaconVote) Validate() error {
	if b == nil {
		return NewError(BeaconVoteNilCheckpointErrorCode, "nil beacon vote")
	}
	if b.Source == nil || b.Target == nil {
		return NewError(BeaconVoteNilCheckpointErrorCode, "nil source or target checkpoint")
	}
	if b.AttestationDataIndex > 1 {
		return NewError(BeaconVoteInvalidIndexErrorCode,
			fmt.Sprintf("attestation data index %d must be 0 or 1", b.AttestationDataIndex))
	}
	if b.Source.Epoch >= b.Target.Epoch {
		return NewError(AttestationSourceNotLessThanTargetErrorCode, "attestation data source >= target")
	}
	return nil
}

// ValidatorConsensusData holds all relevant data about proposer duty for consensus
// ValidatorConsensusData holds all relevant duty and data Decided on by consensus
type ValidatorConsensusData struct {
	// Duty max size is
	// 			8 + 48 + 6*8 + 13*8 + 1 = 209
	Duty ValidatorDuty
	// Version is the duty's fork; it must be Gloas (SIP #94 §2 and §4), as operators must stamp the decided value
	// identically.
	Version spec.DataVersion
	// DataSSZ is the duty's data: for a proposer, the SSZ-encoded gloas.GloasProposalData, the block plus the §6
	// payload_root (SIP #94 §4); for an aggregator, the Gloas AggregateAndProof; for a sync committee contribution,
	// the Contributions. A Gloas block carries a payload bid rather than the payload, so it stays far below this
	// bound (2^23, kept from the pre-Gloas BlockContents sizing).
	DataSSZ []byte `ssz-max:"8388608"`
}

// versionJSON is the JSON codec for a consensus-data Version: go-eth2-client's fork string for a version it
// names, and the bare number for any other (0 included), which go-eth2-client would write as "unknown" and
// could not read back. Decoding accepts the string (any case), the number, and a missing/null value (as
// version 0).
type versionJSON spec.DataVersion

func (v versionJSON) MarshalJSON() ([]byte, error) {
	dv := spec.DataVersion(v)
	if dv.String() == "unknown" { // no fork string that reads back
		return json.Marshal(uint64(dv))
	}
	return dv.MarshalJSON()
}

func (v *versionJSON) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		*v = 0
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		var dv spec.DataVersion
		if err := dv.UnmarshalJSON(data); err != nil {
			return err
		}
		*v = versionJSON(dv)
		return nil
	}
	var n uint64
	if err := json.Unmarshal(data, &n); err != nil {
		return err
	}
	*v = versionJSON(n)
	return nil
}

// MarshalJSON/UnmarshalJSON write Version through versionJSON, listing the fields explicitly to keep the key
// order (Duty, Version, DataSSZ); a new struct field must be added to both (TestValidatorConsensusDataJSONFieldsInSync).
func (cd *ValidatorConsensusData) MarshalJSON() ([]byte, error) {
	return json.Marshal(&struct {
		Duty    ValidatorDuty
		Version versionJSON
		DataSSZ []byte
	}{cd.Duty, versionJSON(cd.Version), cd.DataSSZ})
}

func (cd *ValidatorConsensusData) UnmarshalJSON(data []byte) error {
	aux := &struct {
		Duty    ValidatorDuty
		Version versionJSON
		DataSSZ []byte
	}{}
	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	cd.Duty, cd.Version, cd.DataSSZ = aux.Duty, spec.DataVersion(aux.Version), aux.DataSSZ
	return nil
}

// Validate checks the data of the duty's role:
//   - proposer: the rules of ValidatedBlockData
//   - aggregator: the data decodes as a Gloas AggregateAndProof (see GetAggregateAndProof)
//   - sync committee contribution: the data decodes as Contributions at the Gloas version (see
//     GetSyncCommitteeContributions)
//
// A voluntary exit has no consensus data, and any other role is unknown.
func (cd *ValidatorConsensusData) Validate() error {
	switch cd.Duty.Type {
	case BNRoleAggregator:
		if _, _, err := cd.GetAggregateAndProof(); err != nil {
			return err
		}
	case BNRoleProposer:
		if _, err := cd.ValidatedBlockData(); err != nil {
			return err
		}
	case BNRoleSyncCommitteeContribution:
		if _, err := cd.GetSyncCommitteeContributions(); err != nil {
			return err
		}
	case BNRoleVoluntaryExit:
		return NewError(ValidatorExitNoConsensusDataErrorCode, "voluntary exit has no consensus data")
	default:
		return NewError(UnknownDutyRoleDataErrorCode, "unknown duty role")
	}
	return nil
}

// ValidatedBlockData returns the proposal if it passes these rules, for a caller that checks it further:
//   - the duty is a proposer duty
//   - the proposal decodes as Gloas proposal data (see GetBlockData)
//   - none of the block's lists is over its Gloas limit. They are progressive lists, which decoding does not
//     bound, and the beacon chain rejects a block over any of them (gloas.BeaconBlock.ValidateListLimits)
func (cd *ValidatorConsensusData) ValidatedBlockData() (*gloas.GloasProposalData, error) {
	if cd.Duty.Type != BNRoleProposer {
		return nil, NewError(UnknownDutyRoleDataErrorCode, "unknown duty role")
	}
	proposal, err := cd.GetBlockData()
	if err != nil {
		return nil, err
	}
	if err := proposal.Block.ValidateListLimits(); err != nil {
		return nil, WrapError(ProposerBlockListLimitErrorCode, err)
	}
	return proposal, nil
}

// GetBlockData decodes the proposal: the Gloas block and the §6 payload_root carried with it (SIP #94 §4).
func (cd *ValidatorConsensusData) GetBlockData() (*gloas.GloasProposalData, error) {
	if cd.Version != gloas.DataVersionGloas {
		return nil, WrapError(UnknownBlockVersionErrorCode, fmt.Errorf("unknown block version %d", cd.Version))
	}
	proposalData, err := gloas.DecodeGloasProposalData(cd.DataSSZ)
	if err != nil {
		return nil, WrapError(UnmarshalSSZErrorCode, fmt.Errorf("could not unmarshal gloas proposal data: %w", err))
	}
	return proposalData, nil
}

func (cd *ValidatorConsensusData) Encode() ([]byte, error) {
	return cd.MarshalSSZ()
}

func (cd *ValidatorConsensusData) Decode(data []byte) error {
	return cd.UnmarshalSSZ(data)
}

// GetAggregateAndProof decodes the aggregate and proof. At Gloas the aggregate is the Gloas attestation: it
// serializes like Electra's but merkleizes as a progressive container with a progressive-bitlist
// aggregation_bits (EIP-7688 / EIP-7916), so the aggregate-and-proof root, the aggregator's signing root,
// differs from Electra's (SIP #94 §2).
func (cd *ValidatorConsensusData) GetAggregateAndProof() (*spec.VersionedAggregateAndProof, HashRoot, error) {
	if cd.Version != gloas.DataVersionGloas {
		return nil, nil, WrapError(UnknownVersionErrorCode, fmt.Errorf("unknown aggregate and proof version %d", cd.Version))
	}
	ret := &eth2gloas.AggregateAndProof{}
	if err := ret.UnmarshalSSZ(cd.DataSSZ); err != nil {
		return nil, nil, WrapError(UnmarshalSSZErrorCode, fmt.Errorf("could not unmarshal ssz: %w", err))
	}
	return &spec.VersionedAggregateAndProof{Version: cd.Version, Gloas: ret}, ret, nil
}

// GetSyncCommitteeContributions decodes the sync committee contributions. The Version is pinned to Gloas as for
// the other duties: it is part of the decided value, so operators must stamp it identically.
func (cd *ValidatorConsensusData) GetSyncCommitteeContributions() (Contributions, error) {
	if cd.Version != gloas.DataVersionGloas {
		return nil, WrapError(UnknownVersionErrorCode, fmt.Errorf("unknown sync committee contribution version %d", cd.Version))
	}
	ret := Contributions{}
	if err := ret.UnmarshalSSZ(cd.DataSSZ); err != nil {
		return nil, WrapError(UnmarshalSSZErrorCode, fmt.Errorf("could not unmarshal ssz: %w", err))
	}
	return ret, nil
}
