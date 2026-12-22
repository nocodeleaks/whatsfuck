<!--
Copyright (c) 2026 Rajeh Taher
Licensed under the MIT License. See LICENSE-MIT for details.
-->

# Changelog

All notable HyperMeow changes are documented here. HyperMeow uses commit pseudo-versions from its reviewed `main` branch.

## [Unreleased]

### Post-quantum direct messages

- Integrate the reviewed PQXDH changes from HyperMeow PR #71. Capable clients can opt in to signed ML-KEM-1024 prekeys and PQXDH direct messages on LID devices. Incoming PQXDH decryption uses a separate pairwise ratchet and is available when the store holds the matching keys. The bundled SQLite/PostgreSQL store adds the Kyber tables in schema v20.

### Official upstream sync (2026-12-22)

- Integrate WhatsMeow `f9f3b1a..a05cc9d` for scheduled message metadata,
  scheduled message MEX events, conditional reveal decryption, bot forwarded
  message unwrapping, metadata-only Messenger sends, protobufs `1059353698`,
  and per-device cleanup of buffered event hashes. Preserve the fork's module
  path, Signal implementation, and associated-child handling.
- A pairing code refresh request emits the new `events.PairCodeRefresh`. It
  still emits `events.PairCodeError` with `PairCodeErrorRefreshRequired`, as
  before. Request the new code from only one of the two events.
- `DangerousInternalClient.HandleMexNotification` now returns whether an event
  handler cancelled the acknowledgement.
- The regenerated protobufs no longer have `VpcRequestMessage.RequestID`,
  `MessageContextInfo.LightE2Ee`, or `GroupRootKeyShareEntry.ExpiryTimestampMS`.
  The `CommunityNestingStateAction_NESTING_STATE_*` constants are now
  `CommunityNestingStateAction_PLATFORM_DEFAULT`, `_NESTED`, and `_UNNESTED`,
  as the schema already named them.
- `go.mau.fi/util` v0.12.0 raises `github.com/mattn/go-sqlite3` to v1.14.55.

### Official upstream sync (2026-12-08)

- Integrate WhatsMeow `f1b7985..f9f3b1a` for stream errors, group-cache
  concurrency, app-state keys, message retries, current protobufs, and media
  integrity checks. Preserve the fork's native interactive metadata, Signal
  implementation, and support for legacy rich-response footers.
- HyperMeow `12535f0` clears shared-device and root secrets from trace logs.
- HyperMeow `1790ebe` removes the business metadata node from outbound
  interactive replies and retains the native-flow reply media type.

### Added

- Opt-in concurrent WebSocket connections through `SocketConfig.RaceURLs`, with asynchronous loser cleanup. See [connection options](README.md#connection-options).
- `Client.DisablePostConnectPassiveIQ` to skip the post-connect passive/active IQ when the login payload already declares an active connection.

### Direct message outage hooks

- Added an optional pre-write guard after Signal state persistence and before a
  direct message is written to the WhatsApp socket.
- Added an optional database-outage send signal that skips SQL-backed
  relationship-token reads. Callers must fence session ownership and maintain
  their own durable Signal state before enabling this mode.

### Upstream sync (2026-11-09)

Integrated the complete reviewed official WhatsMeow range `1eec113..f1b7985`
and reviewed HyperMeow through `f432198`.

- Official: protobufs `1052556849`, handshake and keepalive reconnect fixes,
  app state rate-limit backoff and LTHash tolerance, synchronous `server_sync`
  handling, contact removal mutations, grouped receipt variants, event handlers
  called before acking undecryptable messages, and credential redaction in
  `Node.String`.
- HyperMeow, integrated: associated-child unwrapping, the opt-in shadow client,
  opt-in socket racing and the native interactive and carousel builders.
  `BuildBusinessNativeFlowButtonsMessage` now returns an `InteractiveMessage`
  and `events.Message.UnwrapRaw` unwraps `AssociatedChildMessage`.
- HyperMeow, not integrated: deferred AB props acknowledgements, remote Signal
  keys, relaxed native list bounds and hydrated template buttons. See
  `UPSTREAMS.lock.json` for each decision.

### Upstream sync

Integrated the complete reviewed official WhatsMeow range `a23afe3..35ae409`
through 2026-09-21, preserving the previously adapted fork behavior. The
`UPSTREAMS.lock.json` baseline now records the integrated official head.

- Updated WhatsApp Web protobufs and client version to `1047769893`, regenerated
  with the WhatsFuck module path, and updated the reviewed Go dependencies.
- Preserved batched Signal/message-secret storage, LID identity behavior,
  participant-hash reporting, business hooks, and per-connection handler queues.
  Explicit PN senders retain their supplied LID alias even when the upstream
  addressing-mode attribute is absent or inconsistent.
- Added stateless prekey handling, explicit participant phone preference, WASA
  root-secret storage, bot-message fallback decryption, and root-secret routing.
- Integrated companion registration refresh with a nonterminal QR event and
  fixed the upstream cancellation path so an already-dequeued stream error is
  still processed before the connection queue closes.
- Corrected the new rich-response JSON parser: malformed typed values return
  errors, text metadata avoids recursive unmarshalling, and rendering handles
  missing/null primitives safely. Regression tests cover these cases.
- Reviewed all seven HyperMeow candidates through `07d103b`: their changes were
  already integrated or superseded. Recorded each decision without reapplying
  duplicate code or merging the HyperMeow branch.

### Fixed

- Sending a message wrapped in `AssociatedChildMessage` (for example the HD half of an image or video dual upload) now derives the stanza `type` and enc `mediatype` from the child, as WhatsApp Web does, so an HD image child is sent as `type="media"` with `mediatype="image"` instead of `type="text"`. Retry receipts use the same attributes.

### Changed

- `events.Message.UnwrapRaw` opens `AssociatedChildMessage`, as WhatsApp Web opens it as a future-proof wrapper, and sets the new `IsAssociatedChild` flag. The wrapper's `MessageContextInfo` (including `messageAssociation` and its parent key) is overlaid onto the child's context field by field, wrapper fields winning, as WhatsApp Web does; `RawMessage` is left unmodified. Consumers that inspected `Message.AssociatedChildMessage` after unwrapping must check `IsAssociatedChild` or `RawMessage` instead.

### Documentation

- Added an evidence-backed comparison with upstream WhatsMeow.
- Consolidated the root white-box test suite into themed files without removing tests or changing coverage.
- Consolidated handwritten business-app features into `business.go` without changing the exported API.
- Moved committed benchmark reports and heap profiles into `benchmark/barback/testdata/results`; fresh run output remains under the ignored `benchmark/barback/results` workspace.
- Retracted every published semantic version; use `@main` for reviewed commits.
- Established `main` as the sole production source; `dev` remains experimental.

## First public release - 2026-08-10

The first HyperMeow release combines the reviewed `dev` train with upstream WhatsMeow protocol updates through protobuf revision `v1044834443`.

### Added

- Published the standalone `github.com/polymorfa/hypermeow` module while retaining the upstream `whatsmeow` package names.
- Added raw-node compatibility hooks for integrations that need protocol-level observation.
- Added business linked-account and feature-eligibility reads.
- Added business profile, cover photo, product, collection, catalog, cart, visibility, appeal, and merchant-compliance mutations.
- Added validated business message builders for product lists, orders, addresses, lists, and native Flows.
- Added native Flow response metadata handling and exact preservation of JSON number lexemes.
- Added newsletter deletion through generated MEX bindings.
- Added quick-reply app-state actions and events.
- Added atomic label replacement and configurable label/full-sync event emission.
- Added independent history-sync receipt, persistence, and media-deletion controls.
- Added phone-number consent request/share message builders.
- Added LID identity verification-code generation.
- Added username persistence and PN/username-to-LID alias resolution across contacts, groups, notifications, and group membership changes.
- Added optional batched reverse-LID lookup support with bounded query chunks and negative caching.
- Added a reproducible Barback/PostgreSQL benchmark suite for DM, group, history, media, mixed messages, client memory, saturation, phone consent, business operations, and security codes.

### Changed

- Made LIDs the primary Signal identity while retaining phone numbers and usernames as aliases when available.
- Reworked retry-message storage to allocate lazily and retain encoded payloads instead of full protobuf object graphs.
- Added bounded group, device, contact, identity, migration, retry, app-state-key, and PN-to-LID caches with durable stores remaining authoritative.
- Batched PostgreSQL session, identity, message-secret, and alias operations while retaining atomic fallbacks for generic SQL drivers.
- Avoided empty PN-to-LID database transactions and added PostgreSQL pattern indexes for migration-prefix lookups.
- Shared the default HTTP transport across clients while preserving isolation for custom proxy and HTTP-client configuration.
- Preserved the newest history-sync nonce through asynchronous persistence without blocking event delivery.

### Reliability

- Hardened malformed and odd-length binary node decoding.
- Serialized device save/delete operations and made overlapping history-sync nonce writes monotonic.
- Exposed participant-hash mismatches instead of silently accepting inconsistent group state.
- Added bounded handler queues and guarded reconnect behavior at overflow.
- Replaced unsupported Signal-store panics with returned errors.
- Added explicit error handling for receipt misuse, CBC invariant failures, missing signed prekeys, upload read failures, partial writes, and temporary-file cleanup.
- Added compatibility checks and Docker build support for archived WhatsMeow and pre-optimization Barback baselines after the module-path migration.

### Security and privacy

- Redacted business access tokens, cookies, nonces, profile fields, and linked-account payloads from binary-node logs.
- Added strict validation for business payload lengths, prices, product/section counts, mixed native-flow metadata, UTF-8, and trailing JSON.
- Added privacy-cache completeness and bounded failure behavior.
- Added atomic Signal identity insertion and deletion-generation fencing to prevent stale prekey fetches from restoring deleted identities.

### Performance evidence

- The frozen three-repeat system matrix completed 45 bounded workloads with no send failures, queue overflows, or temporary files left behind.
- Against the recorded upstream revision, HyperMeow reduced allocation in all five system scenarios, reduced group-128 send p95 by 79.3%, reduced group-128 client CPU by 58.2%, and reduced group-128 SQL calls by 97.9%.
- The isolated 2,000-client constructor benchmark measured 4,240 bytes of Go heap per HyperMeow client versus 78,929 bytes upstream, a 94.6% reduction in disconnected fixed state.
- The encrypted ping-pong test sustained 1,700 healthy pairs per second versus 900 upstream under the same bounded local environment.

See the [system comparison](benchmark/barback/testdata/results/system-comparison.md), [RAM hardening report](benchmark/barback/testdata/results/ram-hardening.md), and [saturation report](benchmark/barback/testdata/results/maxrate-ping-pong.md) for revisions, limits, caveats, and raw evidence.

### Compatibility notes

- Applications must migrate imports from `go.mau.fi/whatsmeow` to `github.com/polymorfa/hypermeow`.
- A single binary must not link both modules because they register identical generated protobuf descriptors.
- The Polymorfa Signal dependency changes exported Signal parameter types relative to upstream; other exported differences in this release are additive.
