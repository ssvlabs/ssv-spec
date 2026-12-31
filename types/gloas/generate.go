package gloas

// The spec's Gloas (ePBS) containers are of two kinds.
//
// The beacon chain's, which the consensus specs define and the spec uses as they are, are go-eth2-client's
// (v0.30.0+), named in beacon_types.go: the block family, the payload attestation containers and the proposer
// preferences. They are the types the SSV node uses too. beacon_block_chain_root_test.go checks the root of a
// block against a real chain's.
//
// The rest are defined here: GloasProposalData and BlindedExecutionPayloadEnvelope, which are SSV's own, and the
// builder request auth of the builder specs. go-eth2-client has the builder request auth as well, with the same
// encoding and root (shared_containers_test.go).
//
// The types defined here use progressive containers/lists (EIP-7688/7916) that fastssz cannot merkleize, so
// pk910/dynamic-ssz generates the encoders. Regenerate with `go generate`. Hand-written type files are
// snake_case.go; the generated encoders are flatcase *_ssz.go — do not edit those. dynssz-gen overwrites
// them in place (no `rm` first): it type-checks the package to load it, and the hand-written code calls the
// generated methods, so deleting the files first would break generation — a stale encoder for a removed type
// fails the build rather than slipping through.
//go:generate go tool dynssz-gen -config generate.yaml
