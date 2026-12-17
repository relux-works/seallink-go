# SealLink Go · server SDK

The first executable boundary retrieves bytes from standard input and checks a caller-pinned SHA-256 address within a bounded size. Operators can use this with the local [proof mirror](https://github.com/relux-works/seallink-infra). A successful result does not certify a signature, actor, chain view or authorization. The CLI does not store the input.

## Architecture

The public API starts in `content`. An adapter can fetch from any mirror. It passes the original byte stream and the expected type limit to `content.Check`. Failures return no partial result. The 4 MiB absolute cap is a local resource limit. The selected protocol type may require a smaller limit. A candidate found by typed payload ID still needs separate validation of the full signed form.

[SealLink SPEC-01](https://github.com/relux-works/seallink-spec/blob/9abfe735c417efbc908a0e4c7a40f26bf2eabf57/spec/SPEC-01-wire-and-crypto.md) distinguishes these addresses. The design follows Swarma's [authority boundary](https://github.com/relux-works/swarma-docs/blob/dac2201adb3e956685cd67d5c5cf10c04986401d/book/ru/06-granty.md) and [independent retrieval model](https://github.com/relux-works/swarma-docs/blob/dac2201adb3e956685cd67d5c5cf10c04986401d/book/ru/27-socialnyj-sloj.md). The pinned SealLink specification owns wire semantics.

## Planned interfaces

| Boundary | Responsibility | Acceptance case |
|---|---|---|
| Wire | Restricted JCS, typed payloads, threshold signatures, explicit profiles | Byte and refusal parity on the pinned official suites |
| Observation | Select a network, registration, evaluation and horizon hash | Reject the same name after unrelated re-registration |
| Controller | Fold confirmed history and scoped breaks with separately supplied proofs | Preserve a historical result after a later control transfer |
| Executor | Pure decisions, durable reservations, independent witness and reconciliation | Resolve one pending operation after restart without a second effect |
| CLI | Stable structured evidence, precise failure class and measured coverage | Differentiate unavailable proof and permanent withdrawal |

The Go implementation track is separate from the Rust client. Future qualification needs recorded provenance, independent design and results against published vectors. The current code does not claim clean-room status or invoke another verifier.

## Tools

Use Go 1.22 or later. No third-party modules or live services are needed.

```sh
mkdir -p .temp
go vet ./...
go build -o .temp/seallink ./cmd/seallink
sh examples/check.sh .temp/seallink
printf abc | .temp/seallink -max 3 ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad
```

The example checks input length, digest and encoding failures. With the sibling infrastructure checkout, compare the public signed fixture using its full address.

```sh
.temp/seallink ea14cb9f34cc99d6930a879c5ff16ebd8995ce28f1e2abebd1da7a44188bd3f2 < ../seallink-infra/fixtures/notary.jcs
```

The CLI prints only length, digest and a byte-only assurance label. Exit 0 indicates a match, 1 a failed read or integrity check and 2 invalid arguments.
