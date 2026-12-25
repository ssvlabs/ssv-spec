# SSV Specifications - Networking

This folder contains networking specification and additional documentation for `SSV.Network`.

## Documents

- [Network Specification](./SPEC.md)
- [Network Configuration](./CONFIG.md)
- [Network Forks](./FORKS.md)
- [Pubsub Scoring](./SCORING.md)

## Message validation

[`validation`](./validation) holds the reference of the message validation rules that the Gloas fork adds or changes ([SIP #94](https://github.com/ssvlabs/SIPs/pull/94) §7), and of the limit on the full data of a consensus message. The rules from before Gloas are not in it. Its spec tests are in [`spectest`](./spectest): messages received in order, each with the verdict expected for it.

---
