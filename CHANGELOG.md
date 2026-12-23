<!--
Copyright (c) 2026 Rajeh Taher
Licensed under the MIT License. See LICENSE-MIT for details.
-->

# Changelog

All notable HyperMeow changes are documented here. HyperMeow uses commit pseudo-versions from its reviewed `main` branch.

## [Unreleased]

### Post-quantum direct messages

- Integrate the reviewed PQXDH changes from HyperMeow PR #71. Capable clients can opt in to signed ML-KEM-1024 prekeys and PQXDH direct messages on LID devices. Incoming PQXDH decryption uses a separate pairwise ratchet and is available when the store holds the matching keys. The bundled SQLite/PostgreSQL store adds the Kyber tables in schema v20.

### Official upstream sync, second round (2026-12-22)

- Integrate WhatsMeow `64f7de6`: protobufs and client version `1060380832`.
  The `waCert` package is regenerated from `WAWebProtobufsCert.proto`; its Go
  import path and type names do not change.
- Fix a `send on closed channel` panic when a response arrived while its
  request was being cancelled. A panic there stops the whole process. Ported
  from the open WhatsMeow pull request #1436, which fixes issue #1380. The
  official source had not merged it at the time of this review.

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

### HyperMeow review (2026-12-22)

Reviewed HyperMeow `f432198..16af0ec`, 135 commits from 15 pull requests.
Claude was the reviewer of record for this round; Codex reviewed PRs #58 and
#68 before it became unavailable. `UPSTREAMS.lock.json` records every decision
with its reviewer.

Integrated:

- `fa918b1`: newsletter observations. `NewsletterMessage.ViewCounts`,
  `ViewsCountPresent` and `ForwardsCountPresent` report what the server sent,
  and `NewsletterMilestone` accepts a quoted or numeric position. A message
  whose reaction list is malformed, duplicated or longer than 1000 entries now
  has a nil `ReactionCounts`, and an invalid counter reads as 0 with a warning.
  See [newsletter observations](README.md#newsletter-observations).
- `7e6f9ed`, `3177ae3`: business identity fields. `types.AEAAccountType` on
  `BusinessProfile`, `UserInfo` and `IsOnWhatsAppResponse`;
  `VerifiedName.Serial`, `Issuer` and `PrivacyMode`; and
  `MessageInfo.BizPrivacyMode`. Unkeyed literals of these structs no longer
  compile.
- `cd1603d`: `events.UndecryptableMessage.IsHostedUnavailable` marks a message
  a hosted account could not provide.
- `4812d1b`: `events.Receipt.Class` keeps the class attribute of a receipt.
- `5708d64`: with `DisabledFeatures.Signal`, encrypted status stanzas reach
  `RawNodeHandler` synchronously and in wire order, as messages already did.
- `c5ff584`, `f2bded8`, `362d08a`, `152c751`: opt-in stream uploads.
  `Client.UploadStream` and `Client.UploadEncryptedStream` upload media from an
  `UploadSource` without holding the file in memory. Documents whose encrypted
  length is above 50 MiB go up in WhatsApp Web's chunked form, one request per
  byte range and then a finalize request; other media go up in one streamed
  request. The chunked form was tested against a fake host only.
- `3ae9ea2`: tests for hosted device 99, which the fork already handled.

Changes that reach existing code:

- `MediaConnHost` gains `Fallback`, `FallbackHostname` and `UploadTypes`. It can
  no longer be compared with `==` or used as a map key; use `Hostname`.
- `Upload`, `UploadReader` and the newsletter uploads now return an error when
  the host answers with more than 64 KiB, or with data after the JSON object.
- Fork follow-up to the stream uploads: they send the `Origin`, `Referer` and
  `User-Agent` that `Upload` sends, and an unexpected type in the new host
  attributes cannot fail a media connection refresh.

Not integrated. The open decisions were then checked against QuePasa, the
application this fork is built for, and the lock records the outcome.

Still pending (`manual_review` in the lock), each with the test that settles it:

- Hosted Signal addressing (`fbb9b50`, `f826db6`, `ee6a587`). The fork decrypts
  a message from a hosted device 99 under the regular address and encrypts to
  it under the hosted one, as official WhatsMeow does. QuePasa serves
  coexistence accounts, so this can matter. Test: for a contact known to be a
  coexistence account, look for `whatsmeow_sessions` rows ending in `:99` under
  both address forms, and for undecryptable messages from device 99.
- The hosted account flag `996bb2c`. QuePasa reads the coexistence state from
  the stored device identity instead. Test: check that a session known to be a
  coexistence account is reported as one. If it is not, port this commit with
  its migration renumbered, because it collides with the fork's schema v20.
- `83be949`, which makes `SendMessage` refuse `buttonsMessage` and names every
  native flow `mixed`. QuePasa's forms, buttons and carousels rely on the
  fork's current flow names, last validated against phones on 2026-10-16.
  Test: send one of each interactive type with the current build.
- `ConnectGate` (PR #86). QuePasa does not use it. Whether it should is a
  design decision for QuePasa, and the commits refactor the frame handler.

Rejected after that check, because QuePasa has no use for them:

- Sticker packs (PR #59). QuePasa sends single stickers only. One of the
  commits, `114743d`, changes the receipt path of every protocol message.
- Guarded sends (PR #60). QuePasa already uses the direct message outage hooks.
- `d84cc1c`, which stops reconnecting when no `RefreshCAT` is configured. The
  CAT belongs to Messenger clients, which QuePasa does not run.
- `48af73e`, prekey device identities, whose only user is remote Signal.
- Post-quantum Noise (PR #79), which adds the `circl` dependency and has
  loopback tests only.
- Follow-ups of rejected series: `48df15a`, `56ecb5d`, `27d3157`, `7359f0a`,
  `d5e902b` and `76026f8`.
- From the 2026-11-09 round: deferred AB props acknowledgements, remote Signal
  keys, relaxed native list bounds and hydrated template buttons.

Rejected in the review itself: guest login (PR #58); status session isolation
and its reset handling, the core of PR #68; the remote Signal follow-ups of
PR #69; the hydrated template fix `98e4884`; three fixes of PR #65 that
official WhatsMeow or the fork already covers; and documentation or formatting
commits. Official commits and merge commits inside the range are recorded as
rejected, as in earlier rounds.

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
