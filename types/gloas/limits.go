package gloas

import (
	"fmt"

	eth2gloas "github.com/attestantio/go-eth2-client/spec/gloas"
)

// The list limits of a Gloas block, from consensus-specs at the snapshot SIP #94 pins. The block's lists are
// progressive (EIP-7916), so their types carry no bound and decoding checks none: the beacon chain asserts the
// limits in its state transition (process_operations, apply_parent_execution_payload,
// is_valid_indexed_attestation) and rejects a block over any of them.
//
// Not limited here: a payload's deposit requests, which the state transition does not limit either, and the
// attestations' aggregation bits, whose length must equal the size of their committees in the beacon state, which
// the spec does not have.
const (
	MaxProposerSlashings     = 16 // MAX_PROPOSER_SLASHINGS
	MaxAttesterSlashings     = 1  // MAX_ATTESTER_SLASHINGS_ELECTRA
	MaxAttestations          = 8  // MAX_ATTESTATIONS_ELECTRA
	MaxVoluntaryExits        = 16 // MAX_VOLUNTARY_EXITS
	MaxBLSToExecutionChanges = 16 // MAX_BLS_TO_EXECUTION_CHANGES
	MaxPayloadAttestations   = 4  // MAX_PAYLOAD_ATTESTATIONS
	// MaxDeposits is the number of deposits a block body may carry: none. Deposits reach the chain as execution
	// requests, and process_operations asserts that the body's list is empty.
	MaxDeposits = 0
	// MaxAttestingIndices is the most attesting indices either attestation of an attester slashing may hold,
	// MAX_VALIDATORS_PER_COMMITTEE * MAX_COMMITTEES_PER_SLOT: is_valid_indexed_attestation rejects more.
	MaxAttestingIndices = 2048 * 64

	MaxWithdrawalRequestsPerPayload     = 16 // MAX_WITHDRAWAL_REQUESTS_PER_PAYLOAD
	MaxConsolidationRequestsPerPayload  = 2  // MAX_CONSOLIDATION_REQUESTS_PER_PAYLOAD
	MaxBuilderDepositRequestsPerPayload = 64 // MAX_BUILDER_DEPOSIT_REQUESTS_PER_PAYLOAD
	MaxBuilderExitRequestsPerPayload    = 16 // MAX_BUILDER_EXIT_REQUESTS_PER_PAYLOAD

	// MaxBlobCommitmentsPerBlock is MAX_BLOB_COMMITMENTS_PER_BLOCK, the most blob commitments a bid can carry
	// under any blob schedule. The chain's limit for an epoch (max_blobs_per_block) is at most this, and is the
	// beacon node's to check: the spec has no blob schedule.
	MaxBlobCommitmentsPerBlock = 4096
)

// listLimit is one of a block's lists: its name, its length and the most it may hold.
type listLimit struct {
	name       string
	len, limit int
}

// ValidateListLimits checks each of the block's lists against its Gloas limit (see the constants above). A block
// over one is invalid on chain, so a cluster that signed it would lose the slot at publication.
func ValidateListLimits(block *BeaconBlock) error {
	if block == nil || block.Body == nil {
		return fmt.Errorf("nil block body")
	}
	body := block.Body
	lists := []listLimit{
		{"proposer slashings", len(body.ProposerSlashings), MaxProposerSlashings},
		{"attester slashings", len(body.AttesterSlashings), MaxAttesterSlashings},
		{"attestations", len(body.Attestations), MaxAttestations},
		{"deposits", len(body.Deposits), MaxDeposits},
		{"voluntary exits", len(body.VoluntaryExits), MaxVoluntaryExits},
		{"BLS to execution changes", len(body.BLSToExecutionChanges), MaxBLSToExecutionChanges},
		{"payload attestations", len(body.PayloadAttestations), MaxPayloadAttestations},
	}
	for _, slashing := range body.AttesterSlashings {
		if slashing == nil {
			continue
		}
		for _, attestation := range []*eth2gloas.IndexedAttestation{slashing.Attestation1, slashing.Attestation2} {
			if attestation != nil {
				lists = append(lists, listLimit{"attesting indices in a slashing's attestation", len(attestation.AttestingIndices), MaxAttestingIndices})
			}
		}
	}
	if requests := body.ParentExecutionRequests; requests != nil {
		lists = append(lists,
			listLimit{"withdrawal requests", len(requests.Withdrawals), MaxWithdrawalRequestsPerPayload},
			listLimit{"consolidation requests", len(requests.Consolidations), MaxConsolidationRequestsPerPayload},
			listLimit{"builder deposit requests", len(requests.BuilderDeposits), MaxBuilderDepositRequestsPerPayload},
			listLimit{"builder exit requests", len(requests.BuilderExits), MaxBuilderExitRequestsPerPayload},
		)
	}
	if bid := body.SignedExecutionPayloadBid; bid != nil && bid.Message != nil {
		lists = append(lists, listLimit{"blob KZG commitments", len(bid.Message.BlobKZGCommitments), MaxBlobCommitmentsPerBlock})
	}
	for _, list := range lists {
		if list.len > list.limit {
			return fmt.Errorf("%d %s, over the limit of %d", list.len, list.name, list.limit)
		}
	}
	return nil
}
