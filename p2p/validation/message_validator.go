package validation

import (
	"sync"
	"time"

	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/libp2p/go-libp2p/core/peer"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/ssv"
	"github.com/ssvlabs/ssv-spec/types"
)

// A message is taken from ClockErrorTolerance + EarlyMessageMargin before its window opens, to LateMessageMargin +
// ClockErrorTolerance after it closes. validateArrival has the windows.
const (
	// ClockErrorTolerance is the clock difference expected between nodes.
	ClockErrorTolerance = 50 * time.Millisecond
	// EarlyMessageMargin is how long before its window a message is still taken.
	EarlyMessageMargin = time.Second
	// LateMessageMargin is how long after its window a message is still taken.
	LateMessageMargin = 3 * time.Second
)

// The numbers of SIP #94 §7. Its two budgets of distinct signing roots are the runner's
// ssv.MaxProposerPreferencesDistinctRoots and ssv.MaxBuilderEntries.
const (
	// MinSeedLookahead is the beacon chain's MIN_SEED_LOOKAHEAD: an epoch's proposers are known from the start of
	// the epoch that many before it.
	MinSeedLookahead = 1

	// PTCAttesterTTL and ProposerPreferencesTTL are the roles' lateness limits: a message for a slot is late once
	// the slot that many after it starts.
	PTCAttesterTTL         = 3
	ProposerPreferencesTTL = 2

	// MaxPTCAttesterDutiesPerEpoch is the number of slots of an epoch that a signer may send PTC partial
	// signatures for. The PTC is drawn from a slot's beacon committees, and a validator is in those of one slot
	// per epoch: one duty, and one more for a reorg.
	MaxPTCAttesterDutiesPerEpoch = 2

	// MaxProposerPartialSigs is the number of partial signatures in a proposer's post-consensus message at a Gloas
	// slot: the block's and, for a self-built payload, the envelope's (SIP #94 §4).
	MaxProposerPartialSigs = 2

	// MaxSyncCommitteeContributionPartialSigs is the number of partial signatures in a sync committee
	// contribution's message: one per sync committee index the validator holds.
	MaxSyncCommitteeContributionPartialSigs = 13
)

// roleValidatorRegistration and validatorRegistrationPartialSig are the role and the partial signature type of
// the validator registration, which Gloas retires (SIP #94 §5). The reference has no runner for it and types only
// reserves the two values, but the rules that end the duty at the fork must tell its messages from unknown ones.
const (
	roleValidatorRegistration       = types.RunnerRole(4)
	validatorRegistrationPartialSig = types.PartialSigMsgType(4)
)

// Duties is the node's view of the validators' beacon duties, which the duty assignment rule reads. The rule asks
// about types.BNRolePTCAttester and types.BNRoleProposer.
type Duties interface {
	// Known reports whether the node holds a fresh view of the role's duties for the epoch: one fetched after its
	// latest change of validator set, and after the latest change it saw of the epoch's dependent root. Without
	// one the rule is skipped, not failed. A message can arrive before the duties do, and a stale view can miss
	// an honest message's duty: a partial signature is sent once, so one ignored by mistake is lost.
	Known(role types.BeaconRole, epoch phase0.Epoch) bool
	// Assigned reports whether the validator holds the role's duty at the slot.
	Assigned(role types.BeaconRole, validator types.ValidatorPK, slot phase0.Slot) bool
}

// MessageValidator is the reference of the message validation rules that Gloas adds or changes (SIP #94 §7), and
// of the limit on a consensus message's full data. It tells whether a message from a peer is accepted, ignored or
// rejected. Message validation reads a message's structure and metadata, never what it signs.
//
// Its rules:
//
//   - Every message: the validation of its own types (SignedSSVMessage.Validate and
//     PartialSignatureMessages.ValidateForSigner), a known role, and a message type that is broadcast.
//   - A consensus message: the role runs consensus, and the full data is within the role's limit.
//   - A partial signature message: one signer, no full data, a type the role admits, no more partial signatures
//     than the role and type allow, and one validator index. For a role that Gloas adds or retires, also a slot
//     on the role's side of the fork.
//   - A partial signature message of a role that Gloas adds, the PTC attester or the proposer preferences: the
//     rules that depend on the receiver. They read the validator's duty at the slot, the time of arrival, what
//     the signer already sent for the slot, and the signer's duties in the epoch.
//   - A validator registration: none is taken after the fork epoch.
//
// It lacks the rules that need what the reference does not model: the validators and their committees (a
// signer's membership, the validator of a validator index, the topic), the operators' keys (the message
// signature) and QBFT. It also lacks the committee's limit on partial signatures, which depends on its number of
// validators, and the receiver-dependent rules of the roles from before Gloas, whose state their consensus
// messages share.
//
// A MessageValidator may be used from several goroutines at once.
type MessageValidator struct {
	network        types.BeaconNetwork
	gloasForkEpoch phase0.Epoch
	duties         Duties

	mu      sync.Mutex
	signers map[signerID]*signerState
}

// NewMessageValidator returns a validator that has received no message, for a network whose Gloas fork is at
// gloasForkEpoch.
func NewMessageValidator(network types.BeaconNetwork, gloasForkEpoch phase0.Epoch, duties Duties) *MessageValidator {
	return &MessageValidator{
		network:        network,
		gloasForkEpoch: gloasForkEpoch,
		duties:         duties,
		signers:        make(map[signerID]*signerState),
	}
}

// Validate returns nil for a message to accept, and otherwise the *Error of the first rule it fails. from is the
// peer that delivered the message, at receivedAt. Only an accepted message is recorded: one that is ignored or
// rejected uses up no budget.
func (v *MessageValidator) Validate(msg *types.SignedSSVMessage, from peer.ID, receivedAt time.Time) error {
	if err := v.validate(msg, from, receivedAt); err != nil {
		return err
	}
	return nil
}

func (v *MessageValidator) validate(msg *types.SignedSSVMessage, from peer.ID, receivedAt time.Time) *Error {
	if msg == nil {
		return rejectf(types.NilSSVMessageErrorCode, "nil message")
	}
	if err := msg.Validate(); err != nil {
		return malformed(err)
	}

	role := msg.SSVMessage.GetID().GetRoleType()
	if !knownRole(role) {
		return rejectf(types.SSVMessageInvalidRoleErrorCode, "unknown role %d", role)
	}

	switch msg.SSVMessage.GetType() {
	case types.SSVConsensusMsgType:
		return v.validateConsensusMessage(msg)
	case types.SSVPartialSignatureMsgType:
		return v.validatePartialSigMessage(msg, from, receivedAt)
	default:
		// DKG messages are not broadcast.
		return rejectf(types.MessageTypeInvalidErrorCode, "message type %d is not broadcast", msg.SSVMessage.GetType())
	}
}

// validateConsensusMessage applies the two rules for a consensus message.
func (v *MessageValidator) validateConsensusMessage(msg *types.SignedSSVMessage) *Error {
	role := msg.SSVMessage.GetID().GetRoleType()

	// Rule: the role runs consensus. The PTC attester and the proposer preferences do not (SIP #94 §3 and §5), like
	// the voluntary exit and the validator registration.
	if _, ok := types.MaxFullDataSize(role); !ok {
		return ErrUnexpectedConsensusMessage
	}

	// Rule: the full data is within the role's limit (see ValidateFullDataSize). The verdict turns on the
	// message's slot, which is the height of its consensus instance.
	if ValidateFullDataSize(msg) != nil {
		qbftMsg := &qbft.Message{}
		if err := qbftMsg.Decode(msg.SSVMessage.GetData()); err != nil {
			return rejectf(types.UnmarshalSSZErrorCode, "could not decode the consensus message: %v", err)
		}
		if !v.isGloas(phase0.Slot(qbftMsg.Height)) {
			return ErrFullDataTooBigBeforeGloas
		}
		return ErrFullDataTooBig
	}

	return nil
}

// validatePartialSigMessage applies the rules for a partial signature message: those that read only the message,
// then those that depend on the receiver.
func (v *MessageValidator) validatePartialSigMessage(msg *types.SignedSSVMessage, from peer.ID, receivedAt time.Time) *Error {
	msgID := msg.SSVMessage.GetID()
	role := msgID.GetRoleType()

	partialSigs := &types.PartialSignatureMessages{}
	if err := partialSigs.Decode(msg.SSVMessage.GetData()); err != nil {
		return rejectf(types.UnmarshalSSZErrorCode, "could not decode the partial signature message: %v", err)
	}

	if err := v.validatePartialSigSemantics(msg, partialSigs); err != nil {
		return err
	}

	v.mu.Lock()
	defer v.mu.Unlock()

	switch role {
	case roleValidatorRegistration:
		// Rule: no registration is taken after the fork epoch. Registrations have no lateness limit, so one with
		// a slot from before the fork could be replayed for good. The fork epoch itself takes those still in
		// flight. An ignore: the rule reads the receiver's clock.
		if v.network.EstimatedEpochAtSlot(v.network.EstimatedSlotAtTime(receivedAt.Unix())) > v.gloasForkEpoch {
			return ErrValidatorRegistrationRetired
		}
		// Its other rules are those from before Gloas.
		return nil
	case types.RolePTCAttester, types.RoleProposerPreferences:
		id := signerID{msgID: msgID, signer: msg.OperatorIDs[0]}
		if err := v.validatePartialSigDutyLogic(msgID, partialSigs, v.signers[id], from, receivedAt); err != nil {
			return err
		}
		v.record(id, partialSigs, from)
		return nil
	default:
		// The receiver-dependent rules of these roles are those from before Gloas.
		return nil
	}
}

// validatePartialSigSemantics applies the rules that read only the message. All of them reject.
func (v *MessageValidator) validatePartialSigSemantics(msg *types.SignedSSVMessage, partialSigs *types.PartialSignatureMessages) *Error {
	role := msg.SSVMessage.GetID().GetRoleType()
	slot := partialSigs.Slot

	// Rule: one signer.
	if len(msg.OperatorIDs) != 1 {
		return rejectf(types.MessageAllowsOneSignerOnlyErrorCode, "partial signature message with %d signers", len(msg.OperatorIDs))
	}

	// Rule: no full data.
	if len(msg.FullData) > 0 {
		return ErrPartialSigWithFullData
	}

	// Rule: a known partial signature type.
	if !knownPartialSigType(partialSigs.Type) {
		return ErrUnknownPartialSigType
	}

	// Rule: a type the role admits. The proposer preferences role admits two: the preference's and the builder
	// request auth's, which rides the same duty (SIP #94 §5).
	if !partialSigTypeMatchesRole(partialSigs.Type, role) {
		return ErrPartialSigTypeRoleMismatch
	}

	// Rule: at least one partial signature, and each by the message's signer.
	if err := partialSigs.ValidateForSigner(msg.OperatorIDs[0]); err != nil {
		return malformed(err)
	}

	// Rule: the PTC attester and the proposer preferences do not exist before the fork. A preference sent before
	// the fork passes, as its proposal slot is after it.
	if (role == types.RolePTCAttester || role == types.RoleProposerPreferences) && !v.isGloas(slot) {
		return rejectf(types.SSVMessageInvalidRoleErrorCode, "role %s at slot %d, before Gloas", role, slot)
	}

	// Rule: the validator registration does not exist from the fork on. An honest one has an earlier slot.
	if role == roleValidatorRegistration && v.isGloas(slot) {
		return rejectf(types.SSVMessageInvalidRoleErrorCode, "validator registration at slot %d, a Gloas slot", slot)
	}

	// The two rules below are for a validator's role. A committee's message holds the partial signatures of
	// several validators.
	if role == types.RoleCommittee {
		return nil
	}

	// Rule: no more partial signatures than the role and type allow. Checked here, so that a message over the
	// limit is rejected before a root budget could ignore it. Which roots they sign is the runner's to check.
	if limit := v.maxPartialSigs(role, partialSigs.Type, slot); len(partialSigs.Messages) > limit {
		return ErrTooManyPartialSigs
	}

	// Rule: one validator index.
	for _, partialSig := range partialSigs.Messages {
		if partialSig.ValidatorIndex != partialSigs.Messages[0].ValidatorIndex {
			return ErrInconsistentValidatorIndex
		}
	}

	return nil
}

// maxPartialSigs returns the most partial signatures a message of a validator's role may hold: one, but for three
// cases.
func (v *MessageValidator) maxPartialSigs(role types.RunnerRole, msgType types.PartialSigMsgType, slot phase0.Slot) int {
	switch {
	case role == types.RoleSyncCommitteeContribution:
		return MaxSyncCommitteeContributionPartialSigs
	case role == types.RoleProposerPreferences && msgType == types.RequestAuthPartialSig:
		// One per builder entry (SIP #94 §5).
		return ssv.MaxBuilderEntries
	case role == types.RoleProposer && msgType == types.PostConsensusPartialSig && v.isGloas(slot):
		// By role and slot, not by build path: validation cannot tell whether the decided bid is self-build.
		return MaxProposerPartialSigs
	default:
		return 1
	}
}

// validatePartialSigDutyLogic applies the receiver-dependent rules to a message of the PTC attester or the
// proposer preferences role. All of them ignore, but that a peer's second PTC message is rejected.
func (v *MessageValidator) validatePartialSigDutyLogic(
	msgID types.MessageID,
	partialSigs *types.PartialSignatureMessages,
	signer *signerState,
	from peer.ID,
	receivedAt time.Time,
) *Error {
	role := msgID.GetRoleType()
	slot := partialSigs.Slot
	epoch := v.network.EstimatedEpochAtSlot(slot)

	// Rule: the signer has not advanced to a later slot. The proposer preferences are exempt: a signer holds its
	// whole lookahead of duties at once, so a lower slot is another duty, which the lateness limit bounds.
	if role == types.RolePTCAttester && signer.advancedPast(slot) {
		return ErrSlotAlreadyAdvanced
	}

	// Rule: the validator holds the duty at the message's slot: a PTC assignment, or a proposer assignment at the
	// proposal slot.
	dutyRole := types.BNRolePTCAttester
	if role == types.RoleProposerPreferences {
		dutyRole = types.BNRoleProposer
	}
	if v.duties.Known(dutyRole, epoch) && !v.duties.Assigned(dutyRole, types.ValidatorPK(msgID.GetDutyExecutorID()), slot) {
		return ErrNoDuty
	}

	// Rule: what the signer may send for the slot.
	sent := signer.sentFor(slot)
	switch partialSigs.Type {
	case types.PTCAttesterPartialSig:
		// One message. A second is rejected from the peer that delivered the first, and ignored from another,
		// which cannot know of the first.
		if sent != nil {
			if first, ok := sent.deliveredBy[partialSigs.Type]; ok {
				if first == from {
					return ErrPartialSigTypeCount
				}
				return ErrPartialSigAlreadyReceived
			}
		}
	case types.ProposerPreferencesPartialSig:
		// A preference is sent again when its inputs change, notably the dependent root after a reorg (SIP #94
		// §5), so its messages are counted by distinct signing root.
		if err := validateSigningRootBudget(partialSigs, sent, ssv.MaxProposerPreferencesDistinctRoots); err != nil {
			return err
		}
	case types.RequestAuthPartialSig:
		// One root per builder entry, counted apart from the preference's.
		if err := validateSigningRootBudget(partialSigs, sent, ssv.MaxBuilderEntries); err != nil {
			return err
		}
	}

	// Rule: the message arrives within its slot's window.
	if err := v.validateArrival(role, slot, receivedAt); err != nil {
		return err
	}

	// Rule: no more duties in the epoch than the role has. A duty is a slot the signer sent a message for. The
	// proposer preferences have one per slot, which a signer cannot exceed.
	limit := MaxPTCAttesterDutiesPerEpoch
	if role == types.RoleProposerPreferences {
		limit = int(v.network.SlotsPerEpoch()) // #nosec G115 -- a small constant
	}
	duties := signer.dutiesIn(epoch)
	if sent == nil {
		duties++
	}
	if duties > limit {
		return ErrTooManyDutiesPerEpoch
	}

	return nil
}

// validateSigningRootBudget applies a signer's budget of distinct signing roots for a slot and type. A message is
// ignored if it adds no root, whichever peer delivers it: an honest signer that retries or restarts repeats a
// root, so a repeat proves no fault. It is also ignored if its new roots together exceed the budget, and then
// none of them is recorded. A root that the message holds twice counts once.
func validateSigningRootBudget(partialSigs *types.PartialSignatureMessages, sent *slotState, budget int) *Error {
	var recorded map[[32]byte]struct{}
	if sent != nil {
		recorded = sent.signingRoots[partialSigs.Type]
	}

	newRoots := make(map[[32]byte]struct{})
	for _, partialSig := range partialSigs.Messages {
		if _, ok := recorded[partialSig.SigningRoot]; !ok {
			newRoots[partialSig.SigningRoot] = struct{}{}
		}
	}

	if len(newRoots) == 0 {
		return ErrSigningRootNotNew
	}
	if len(recorded)+len(newRoots) > budget {
		return ErrSigningRootBudgetExceeded
	}
	return nil
}

// validateArrival checks that a message arrives within its slot's window, with the margins.
//
// A PTC partial signature is expected from its slot's start and for PTCAttesterTTL slots: the vote is used within
// its slot and included in the next (SIP #94 §3).
//
// A proposer preference or request auth is for a proposal slot ahead. It is expected from the start of the epoch
// MinSeedLookahead before the slot's, when the proposer becomes known: an earlier one could only reconstruct a
// preference that no node propagates, for a duty the assignment rule cannot check. It is expected until
// ProposerPreferencesTTL slots past its slot, after which it is a replay.
func (v *MessageValidator) validateArrival(role types.RunnerRole, slot phase0.Slot, receivedAt time.Time) *Error {
	firstSlot, ttl := slot, phase0.Slot(PTCAttesterTTL)
	if role == types.RoleProposerPreferences {
		epoch := v.network.EstimatedEpochAtSlot(slot)
		if epoch >= MinSeedLookahead {
			epoch -= MinSeedLookahead
		} else {
			epoch = 0
		}
		firstSlot, ttl = v.network.FirstSlotAtEpoch(epoch), ProposerPreferencesTTL
	}

	// A window that opens more than a slot ahead is closed whatever the margin. Compared as slots, since the time
	// of a made-up slot overflows.
	currentSlot := v.network.EstimatedSlotAtTime(receivedAt.Unix())
	if firstSlot > currentSlot+1 {
		return ErrEarlyMessage
	}
	if receivedAt.Before(v.slotStart(firstSlot).Add(-ClockErrorTolerance - EarlyMessageMargin)) {
		return ErrEarlyMessage
	}

	if receivedAt.After(v.slotStart(slot + ttl).Add(LateMessageMargin + ClockErrorTolerance)) {
		return ErrLateMessage
	}
	return nil
}

func (v *MessageValidator) slotStart(slot phase0.Slot) time.Time {
	return time.Unix(v.network.EstimatedTimeAtSlot(slot), 0)
}

// isGloas reports whether the slot is at or after the Gloas fork.
func (v *MessageValidator) isGloas(slot phase0.Slot) bool {
	return v.network.EstimatedEpochAtSlot(slot) >= v.gloasForkEpoch
}

// knownRole reports whether the role is one of the reference's, or the retired validator registration.
func knownRole(role types.RunnerRole) bool {
	switch role {
	case types.RoleCommittee, types.RoleAggregator, types.RoleProposer, types.RoleSyncCommitteeContribution,
		roleValidatorRegistration, types.RoleVoluntaryExit, types.RolePTCAttester, types.RoleProposerPreferences:
		return true
	default:
		return false
	}
}

func knownPartialSigType(msgType types.PartialSigMsgType) bool {
	switch msgType {
	case types.PostConsensusPartialSig, types.RandaoPartialSig, types.SelectionProofPartialSig,
		types.ContributionProofs, validatorRegistrationPartialSig, types.VoluntaryExitPartialSig,
		types.PTCAttesterPartialSig, types.ProposerPreferencesPartialSig, types.RequestAuthPartialSig:
		return true
	default:
		return false
	}
}

// partialSigTypeMatchesRole reports whether the role admits the partial signature type.
func partialSigTypeMatchesRole(msgType types.PartialSigMsgType, role types.RunnerRole) bool {
	switch role {
	case types.RoleCommittee:
		return msgType == types.PostConsensusPartialSig
	case types.RoleAggregator:
		return msgType == types.SelectionProofPartialSig || msgType == types.PostConsensusPartialSig
	case types.RoleProposer:
		return msgType == types.RandaoPartialSig || msgType == types.PostConsensusPartialSig
	case types.RoleSyncCommitteeContribution:
		return msgType == types.ContributionProofs || msgType == types.PostConsensusPartialSig
	case roleValidatorRegistration:
		return msgType == validatorRegistrationPartialSig
	case types.RoleVoluntaryExit:
		return msgType == types.VoluntaryExitPartialSig
	case types.RolePTCAttester:
		return msgType == types.PTCAttesterPartialSig
	case types.RoleProposerPreferences:
		return msgType == types.ProposerPreferencesPartialSig || msgType == types.RequestAuthPartialSig
	default:
		return false
	}
}
