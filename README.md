
# SSV - Secret Shared Validator

## Introduction

Secret Shared Validator ('SSV') is a unique technology that enables the distributed control and operation of an Ethereum validator.

SSV uses an MPC threshold scheme with a consensus layer on top ([Istanbul BFT](https://arxiv.org/pdf/2002.03613.pdf)), 
that governs the network. \
Its core strength is in its robustness and fault tolerance which leads the way for an open network of staking operators 
to run validators in a decentralized and trustless way.

## SSV Spec
This repo contains the spec for SSV.Network node.

### Fork scope

The spec describes the network from the Gloas fork on (ePBS, [SIP #94](https://github.com/ssvlabs/SIPs/pull/94)). Its types, runners and vectors assume the fork has activated, and it leaves the transition across the fork to implementations. An implementation that still runs pre-Gloas slots keeps what the spec dropped for them itself: the 112-byte `BeaconVote`, the pre-Gloas proposer and aggregator paths, and the validator-registration duty. For the pre-Gloas spec and its vectors, use the last commit before the Gloas change, here and in the vectors mirror ([ssvlabs/spec-tests](https://github.com/ssvlabs/spec-tests)).

Message validation is the one part that reads the fork epoch. Its reference ([`p2p/validation`](p2p/validation)) has the rules that SIP #94 §7 adds or changes, and some of those turn on the fork: the two Gloas roles do not exist before it, and the validator registration ends at it. The rules from before Gloas that the fork leaves alone are not in the reference.

The spec does not include Boole, the fork that moves the aggregator and sync committee contribution duties into an aggregator-committee runner. Here the two run as their own single-validator runners, under runner roles 1 and 3. SIP #94 §2 covers them as the retained single-validator aggregation path and the standalone sync committee contribution, while its §3 still describes those two roles as reserved. The aggregator value check also makes two slot checks that the SIP does not state: the value's duty slot is the running duty's, and the aggregate's attestation is of the duty's slot. It holds the value to a largest size too (`types.MaxAggregatorValueSize`), since decoding does not bound a Gloas aggregate. That size is the limit message validation sets on the full data of an aggregator's consensus message: each role has one, the size of its largest value (`types.MaxFullDataSize`). The sync committee contribution value check makes the same two slot checks, of the value's duty slot and of each contribution's slot, and two more that the SIP does not state either: the value holds at least one contribution, and none twice.

The spec also takes each validator's fee recipient as given. SIP #94 §5 fixes the address a proposal's preferences sign: the owner's fee recipient as of a cutoff, the start of the epoch `MIN_SEED_LOOKAHEAD` epochs before the proposal's, with signing deferred until contract events are known past it. Resolving that address and deferring the signature are left to implementations too. The proposer-preferences runner signs `Share.FeeRecipientAddress` as it is, and the proposer value check holds an external bid to the same address.

### SSVMessage
SSV network message is called SSVMessage, it includes a MessageID and MsgType to route messages within the SSV node code, and, data for the actual message (QBFT/ pre/ Post consensus messages for example).

Any message data struct must be signed and nested within a signed message struct which follows the MessageSignature interface. 
A signed message structure includes the signature over the data structure, the signed root and signer list.

#### QBFT Message
This type of message is used for all consensus messages 
```go
type Message struct {
	MsgType    MessageType
	Height     Height // QBFT instance Height
	Round      Round  // QBFT round for which the msg is for
	Identifier []byte // instance Identifier this msg belongs to
	Data       []byte
}
```

#### Partial Signature Message
Used for pre and post consensus signatures for collecting partial BN signatures and then reconstructing them
```go
type PartialSignatureMessage struct {
    Type             PartialSigMsgType
    PartialSignature []byte // The beacon chain partial Signature for a duty
    SigningRoot      []byte // the root signed in PartialSignature
    Signers          []types.OperatorID
}
```

### Signing messages
The KeyManager interface has a function to sign roots, a slice of bytes. 
The root is computed over the original data structure (which follows the MessageRoot interface), domain and signature type.

**Use ComputeSigningRoot and ComputeSignatureDomain functions for signing**
```go
func ComputeSigningRoot(data MessageRoot, domain SignatureDomain) ([]byte, error) {
    dataRoot, err := data.GetRoot()
    if err != nil {
        return nil, errors.Wrap(err, "could not get root from MessageRoot")
    }

    ret := sha256.Sum256(append(dataRoot[:], domain...))
    return ret[:], nil
}
```
```go
func ComputeSignatureDomain(domain DomainType, sigType SignatureType) SignatureDomain {
    return SignatureDomain(append(domain, sigType...))
}
```

Domain Constants:

| Domain         | Value                         | Description                       |
|----------------|-------------------------------|-----------------------------------|
| Primus Testnet | DomainType ("primus_testnet") | Domain for the the Primus testnet |

Signature type Constants:

| Signature Type       | Value                | Description                              |
|----------------------|----------------------|------------------------------------------|
| QBFTSignatureType          | [] byte {1, 0, 0, 0} | SignedMessage specific signatures        |
| PartialSignatureType | [] byte {2, 0, 0, 0} | PostConsensusMessage specific signatures |
| DKGSignatureType | [] byte {3, 0, 0, 0} | PostConsensusMessage specific signatures |

## Validator and Runners
A validator instance is created for each validator independently, each validator will have multiple Runner for each beacon chain duty type (Attestations, Blocks, etc.)
Duty runners are responsible for processing incoming messages and act upon them, completing a full beacon chain duty cycle.

Each duty starts by calling the StartNewDuty func in the respective Runner.
StartNewDuty might return error if can't start a new duty, depending on the previous duty life cycle.
As a general rule, when a runner is executing a duty in the consensus phase, a new duty can't start.
Pre/ Post partial signature collection will not enable starting a new duty if not completed except if timed out.

**Attestation Duty Full Cycle:**\
-> Wait to slot 1/4\
&nbsp;&nbsp;&nbsp;-> Received new beacon chain duty\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Check can start a new consensus instance\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Come to consensus on duty + attestation data\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Broadcast and collect partial signature to reconstruct signature\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Reconstruct signature, broadcast to BN

**Block Proposal Duty Full Cycle:**\
-> Received new beacon chain duty\
&nbsp;&nbsp;&nbsp;-> Check can start a new consensus instance\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Sign partial RANDAO and wait for other signatures\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Come to consensus on duty + beacon block + payload root (of a self-built payload)\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Broadcast and collect partial signatures of the block and, for a self-built payload, of its envelope\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Reconstruct the block signature, broadcast to BN\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Reconstruct the envelope signature; the operator that built the payload broadcasts the envelope to BN

**Attestation Aggregator Duty Full Cycle:**\
-> Received new beacon chain duty\
&nbsp;&nbsp;&nbsp;-> Check can start a new consensus instance\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Sign partial selection proof and wait for other signatures\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Wait to slot 1/2\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Come to consensus on duty + aggregated selection proof\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Broadcast and collect partial signature to reconstruct signature\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Reconstruct signature, broadcast to BN

**Sync Committee Duty Full Cycle:**\
-> Wait to slot 1/4\
&nbsp;&nbsp;&nbsp;-> Received new beacon chain duty\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Check can start a new consensus instance\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Come to consensus on duty + sync message\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Broadcast and collect partial signature to reconstruct signature\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Reconstruct signature, broadcast to BN

**Sync Committee Aggregator Duty Full Cycle:**\
-> Received new beacon chain duty\
&nbsp;&nbsp;&nbsp;-> Check can start a new consensus instance\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Locally get sync subcommittee indexes for slot\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Partial sign contribution proofs (for each subcommittee) and wait for other signatures\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> wait to slot 1/2\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Come to consensus on duty + contribution (for each subcommittee)\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Broadcast and collect partial signature to reconstruct signature\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Reconstruct signature, broadcast to BN

**PTC Attestation Duty Full Cycle:**\
-> Wait to slot 3/4, or until the payload and its blob data are seen\
&nbsp;&nbsp;&nbsp;-> Received new beacon chain duty\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Get the payload attestation data from BN (the duty runs no consensus instance)\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Sign partial payload attestation and wait for other signatures of the same data\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Reconstruct signature, broadcast to BN

**Proposer Preferences Duty Full Cycle:**\
-> Received new beacon chain duty, for a proposal slot ahead\
&nbsp;&nbsp;&nbsp;-> Sign partial proposer preferences (fee recipient and target gas limit) and wait for other signatures of the same preferences (the duty runs no consensus instance)\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Reconstruct signature, broadcast to BN\
&nbsp;&nbsp;&nbsp;-> Sign a partial request auth for each configured builder and wait for other signatures\
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;-> Reconstruct the signatures, hand them to BN for the builders

A runner holds a State which keeps progress for all stages of duty execution: pre/ post consensus messages. A runner whose duty has a consensus stage also holds a QBFT controller for processing QBFT messages.
Partial signatures are collected and reconstructed (when threshold reached) to be broadcasted to the BN network.

## Validator Share
A share is generated and broadcasted publicly when a new SSV validator is registered to its operators.
Shares include: 
- Node ID: The Operator ID the share belongs to
- Validator Public Key
- Committee: An array of Nodes that constitute the SSV validator committee. A node must include it's NodeID and share public key.
- Domain

```go
type Share struct {
    OperatorID            OperatorID
    ValidatorPubKey       ValidatorPK
    SharePubKey           []byte
    Committee             []*Operator
    Quorum, PartialQuorum uint64
    DomainType            DomainType
    Graffiti              []byte
}
```

## Node
A node represents a registered SSV operator, each node has a unique ID and encryption key which is used to encrypt assigned shares.
NodeIDs are extremely important as they are used when splitting a validator key via Shamir-Secret-Sharing, later on they are used to verify messages and reconstruct signatures.

Shares use the Node data (for committee) to verify that incoming messages were signed by a committee member

```go
type Node struct {
    NodeID NodeID
    PubKey []byte
}
```

### NodeID and share creation example
NodeID is unique to each node, starting from ID 1 and incrementally going froward. 
Each ValidatorPK has a committee of nodes, each with a unique ID, share and share public key. 

f(x) = a0 + a1X + a2X^2+a3X^3 + ... + ak-1X^(k-1)\
f(0) = a0 = secret\
Share1 = f(NodeID1)\
Share1 = f(NodeID1)\
...

### Spec tests
The [spec tests](ssv/spectest) are a generated as a json file that can be run in any implementation. They test the various flows within the SSV package, treating the consensus protocol as as black box.  
To generate all json spec tests, run:

```console
foo@bar:~$ go generate ./...
```
Then run all tests

```console
foo@bar:~$ make test
```

The generated JSONs are not committed here — they are written to a sibling `spec-tests` directory (`<parent-of-ssv-spec>/spec-tests/<module>`), so `go generate ./...` must run before `make test`. See [.github/workflows/README.md](.github/workflows/README.md#running-locally) for the full local setup, including the caveat about multiple checkouts sharing one `spec-tests` directory.
