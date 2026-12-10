package maxmsgsize

import (
	"github.com/OffchainLabs/go-bitfield"
	eth2gloas "github.com/attestantio/go-eth2-client/spec/gloas"
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
)

// GloasAttestationWrapper wraps go-eth2-client's Gloas attestation, the container the spec decodes an aggregate
// as (SIP #94 §2), to give it Encode/Decode methods.
type GloasAttestationWrapper struct {
	*eth2gloas.Attestation
}

func (w *GloasAttestationWrapper) Encode() ([]byte, error) {
	return w.MarshalSSZ()
}

func (w *GloasAttestationWrapper) Decode(data []byte) error {
	return w.UnmarshalSSZ(data)
}

// maxBeaconChainAggregationBits is the most aggregation bits an attestation has on the beacon chain:
// MAX_VALIDATORS_PER_COMMITTEE * MAX_COMMITTEES_PER_SLOT.
const maxBeaconChainAggregationBits = 131072

func maxGloasAttestation() *GloasAttestationWrapper {
	return &GloasAttestationWrapper{
		Attestation: &eth2gloas.Attestation{
			AggregationBits: bitfield.NewBitlist(maxBeaconChainAggregationBits),
			Data: &phase0.AttestationData{
				Slot:            1,
				Index:           0,
				BeaconBlockRoot: [32]byte{1},
				Source: &phase0.Checkpoint{
					Epoch: 1,
					Root:  [32]byte{1},
				},
				Target: &phase0.Checkpoint{
					Epoch: 1,
					Root:  [32]byte{1},
				},
			},
			Signature:     phase0.BLSSignature([96]byte{1}),
			CommitteeBits: bitfield.NewBitvector64(),
		},
	}
}

// MaxGloasAttestation pins the encoded size of the largest attestation the beacon chain produces: one with
// aggregation bits for every validator of every committee of a slot. It is the beacon-chain maximum, not a bound
// of the container: the Gloas aggregation bits are a progressive bitlist, and the aggregator value carries the
// aggregate inside its AggregateAndProof, bounded only by the consensus data's DataSSZ limit.
func MaxGloasAttestation() *StructureSizeTest {
	return NewStructureSizeTest(
		"max GloasAttestation",
		testdoc.StructureSizeTestMaxGloasAttestationDoc,
		maxGloasAttestation(),
		16621,
		// Not a tag maximum: the aggregation bits are a progressive bitlist, with no ssz-max tag to be at.
		false,
	)
}
