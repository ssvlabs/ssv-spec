package gloas

import (
	eth2gloas "github.com/attestantio/go-eth2-client/spec/gloas"
)

// The Gloas beacon chain containers that the spec uses as the consensus specs define them are go-eth2-client's
// (see generate.go). They are named here so that the spec's own Gloas types and these read as one package.
type (
	// BeaconBlock is the Gloas beacon block, the block of the §4 proposer duty. Its body commits to the execution
	// payload through a bid rather than holding it: the payload ships in the envelope (§6).
	BeaconBlock = eth2gloas.BeaconBlock
	// BeaconBlockBody is the Gloas block body. Versus Electra it drops the execution payload, the execution
	// requests and the blob KZG commitments, and adds the SignedExecutionPayloadBid, the PayloadAttestations of
	// the previous slot and the ParentExecutionRequests.
	BeaconBlockBody = eth2gloas.BeaconBlockBody
	// SignedBeaconBlock is a BeaconBlock with the proposer's signature.
	SignedBeaconBlock = eth2gloas.SignedBeaconBlock

	// ExecutionPayloadBid is the bid a block commits to. For a self-built payload its BuilderIndex is
	// BuilderIndexSelfBuild.
	ExecutionPayloadBid = eth2gloas.ExecutionPayloadBid
	// SignedExecutionPayloadBid is an ExecutionPayloadBid with its builder's signature, or for a self-built
	// payload the proposer's.
	SignedExecutionPayloadBid = eth2gloas.SignedExecutionPayloadBid
	// BuilderIndex identifies a builder in the Gloas builder registry. In JSON it is a decimal string, as
	// BuilderIndexSelfBuild is past what a JSON number holds exactly.
	BuilderIndex = eth2gloas.BuilderIndex

	// ExecutionRequests is the Gloas execution requests: Electra's three lists (deposits, withdrawals,
	// consolidations) and the EIP-8282 builder deposits and builder exits. A Gloas beacon node encodes all five,
	// so a block with Electra's three-list container is two offsets short and is rejected as invalid SSZ. The
	// lists are progressive (EIP-7916), which carry no bound of their own (see ValidateListLimits).
	ExecutionRequests = eth2gloas.ExecutionRequests
	// BuilderDepositRequest is the EIP-8282 builder deposit request.
	BuilderDepositRequest = eth2gloas.BuilderDepositRequest
	// BuilderExitRequest is the EIP-8282 builder exit request.
	BuilderExitRequest = eth2gloas.BuilderExitRequest

	// PayloadAttestationData is what a PTC member attests to (SIP #94 §3): whether the execution payload of the
	// block at Slot was present, and its blob data available. It is signed under DomainPTCAttester, at the epoch
	// of Slot.
	PayloadAttestationData = eth2gloas.PayloadAttestationData
	// PayloadAttestationMessage is one PTC member's signed PayloadAttestationData, which the §3 duty submits.
	PayloadAttestationMessage = eth2gloas.PayloadAttestationMessage
	// PayloadAttestation is the aggregate of the PTC's messages that a proposer includes in the block body for the
	// previous slot's payload. SSV does not sign it.
	PayloadAttestation = eth2gloas.PayloadAttestation

	// ProposerPreferences is what a proposer broadcasts for an upcoming proposal slot (SIP #94 §5): the fee
	// recipient and the target gas limit that builders must honor, tied to the proposer lookahead by
	// DependentRoot. It is signed under DomainProposerPreferences, at the epoch of ProposalSlot.
	ProposerPreferences = eth2gloas.ProposerPreferences
	// SignedProposerPreferences is a ProposerPreferences with the validator's signature.
	SignedProposerPreferences = eth2gloas.SignedProposerPreferences
)

// BuilderIndexSelfBuild is BUILDER_INDEX_SELF_BUILD, the builder index of a bid for a payload that the proposer
// builds itself (SIP #94 §4).
const BuilderIndexSelfBuild = eth2gloas.BuilderIndexSelfBuild
