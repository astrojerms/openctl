# openctl Roadmap

Single index of all tracked work across the project. Each entry links
to the detail doc that owns it; this file is the index, not the source
of truth.

- **Controller rollout:** [CONTROLLER.md](CONTROLLER.md) — Phases 1–6
  complete, 4.5 + 5.x followups pending.
- **Target architecture:** [docs/target-architecture.html](docs/target-architecture.html)
  — speculative Phase 7–10 (verifying-trace cache, K3sNode, typed task
  IR, DAG scheduler). Sketch, not committed plan.
- **UI rollout:** [UI.md](UI.md) — shipped resource editing and inspection;
  current homelab workflow delivery is recorded below.
- **Strategic direction:** [docs/direction.md](docs/direction.md) — the
  wedge, audience, scope decisions, and priority tiers the next epics
  serve. [docs/plugin-architecture.md](docs/plugin-architecture.md) is
  the technical spine (plugin interface + Terraform host).

Status legend: `[x]` done, `[~]` in progress, `[ ]` not started,
`[d]` deferred / parked.

---

## In flight

**2026-11-28 — console-first provisioning and reusable deployments**

- [x] Named Proxmox context/bootstrap editor with verified public trust inputs,
  private controller-managed identities, startup-only activation and observed
  node/template/storage/bridge pickers in both guided application flows.
- [x] Explicit QGA-bound guest trust review/publication, fenced to the exact
  reviewed physical identity, IPv4 and fingerprint. Managed filesystem access
  rejects symlinked/public ancestors and publishes trust without overwrites.
- [x] Typed reusable blueprints and immutable named deployment snapshots in
  SQLite. Definition revisions/deletion cannot rewrite existing snapshots.
  Grouped status is saved native history, never live health or a global plan.
- [x] Independent per-resource preview/Apply, durable actor/intent/flag-bound
  recovery, fresh consent and exact-key retransmission. Deterministic consent
  rejection does not reserve an unrecoverable attempt; unknown/pruned work stays
  recovery-only. Tracking deletion preserves infrastructure.
- [x] Real console creation/reuse, revision/deletion isolation, reload recovery,
  strict managed SSH, shipped bootstrap and loopback application readiness within
  the approved one-vCPU/1024-MiB/8-GiB budget. Offline restore preserved new
  bookkeeping and identity state without starting a duplicate controller.
- [x] Tracking-only deletion preserved live task resources; separate native
  cleanup removed the app/VM and guarded task artifacts. Both original guests
  remained running, saved inventory returned to two, and private backups remain.
- [ ] Fresh NVIDIA provisioning and fresh-machine disaster recovery remain
  explicitly unverified release gates; live workloads were preserved.
- Verification and limits:
  [acceptance evidence](docs/homelab-verification.md#console-onboarding-and-reusable-deployment-acceptance).
  Operator workflow: [reusable deployments](QUICKSTART.md#reuse-a-workflow-without-a-global-plan).

**2026-11-28 — first-operator application delivery and interruption recovery**

- [x] Shipped `docker-host-vm` and `compose-application`: supported clean Ubuntu
  bootstrap, pinned/checksummed Compose 5.8.1 and a guest-loopback welcome app.
  Native controller installation no longer requires optional K3s agent payloads.
- [x] Guided ordinary-application console with new/saved guest paths, separate
  reviewed resources, strict controller-host SSH, isolated durable recovery and
  portable YAML/ZIP declarations. Verified guest-key downloads use immutable VM
  identity, verified Proxmox HTTPS and fresh QGA evidence; controller installation
  also requires verified remote SSH.
- [x] Real new-guest/template deployment and an independent clean binary-only
  controller installation, exclusive same-guest handoff and actual console app
  deployment within the approved one-VM budget. No private bootstrap or manual
  Compose upgrade was required.
- [x] Real in-flight controller crash preserved the interrupted request and raw
  reference. Fixed unchanged-intent console reconciliation and unsafe native-app
  cache hits; a freshly reviewed request actually repaired partial remote effects.
  Reviewed Stop/Start independently proved unavailable/restored app health.
  CI also exposed a canceled external-plugin ownership lookup; it now fails
  closed before and after the RPC instead of authorizing deletion from a fast reply.
- [x] Native app/VM cleanup, guarded bootstrap-artifact cleanup, retained private
  offline backups and unchanged running development/Jellyfin workloads.
- [ ] Fresh NVIDIA/Jellyfin provisioning/onboarding remains a release gate:
  the available NVIDIA device serves live Jellyfin and the operator selected
  **preserve live**. Requires unused capacity or separate reassignment approval.
- Verification: focused race-enabled Go checks, full operations/apps packages,
  full UI run plus 111 post-fix affected tests, clean Svelte check, production
  build and actual console/CLI/hardware surfaces. Exact scope and remaining
  limits: [acceptance evidence](docs/homelab-verification.md#first-operator-and-interruption-acceptance).
  Operator path: [first application](QUICKSTART.md#deploy-your-first-application).

**2026-11-27 — bounded real-hardware acceptance**

- [x] Actual console discovery/adoption, physical-identity-preserving resize,
  replacement-safe Delete replay, reproducible pinned first-boot toolchain,
  native Compose rollout/secret refresh, stop/start and guest reboot recovery.
  Native cleanup retained existing workloads and a fresh private backup.
- [x] Current-state offline backup restored and booted alone, with preserved
  controller identity, opaque application state, immutable binding and request
  ledger; fresh provider/application reads succeeded before returning to the
  original controller.
- [x] Existing Jellyfin HEVC playback actually transcoded through NVENC, reached
  bounded natural EOF and produced a decodable HTTP response.
- [x] Hardware-found fixes: installer configuration preflight and actual systemd
  restart; verified multi-key SSH negotiation; explicit supported Compose
  prerequisite; owned partial-create recovery at admission and execution;
  optional Git-history presentation; valid empty log downloads; reference-aware
  drift/watch updates; latest-operation topology state and reactive transitions.
- Verification: focused race-enabled Go tests, 89 affected frontend tests,
  warning-free Svelte check, production UI build, dependent module graphs and
  actual console/CLI surfaces. Detailed evidence and unexercised gates:
  [homelab verification](docs/homelab-verification.md#bounded-consoleapplication-acceptance).
  This is not a fresh GPU deployment, host-power-loss or public-exposure
  acceptance certificate.

**2026-11-27 — homelab control-plane delivery**

- [x] Console first-create previews, exact reviewed submissions, metadata and
  structured secret/reference preservation.
- [x] Live-observation cache checks, visible persistence failures, and opted-in
  missing-resource remediation.
- [x] Immutable Proxmox VM identity binding, managed/owned/dependent deletion
  guards, transactional in-flight reference fencing, and fail-closed inventory.
- [x] Controller-side discovery and connection tests, console/CLI adoption,
  export/release, and explicit legacy tracked-identity confirmation.
- [x] Exclusive `mirror`/`gitops` desired-state authority (K2).
- [x] Standalone `apps.ComposeApplication` and `apps.Jellyfin` lifecycle:
  strict SSH, controller-specific ownership, data-preserving removal, pinned
  Jellyfin rollout, protected onboarding, and independent readiness checks.
- [x] Guided Jellyfin VM/application/storage/GPU/optional-domain manifests.
- Verification: affected Go packages and frontend tests/check/build; actual
  console discovery/adoption and first-create previews against an isolated
  controller/Proxmox simulator. No live homelab deployment or GPU playback
  verification was performed. A passing simulator is not hardware acceptance.

**2026-11-27 — operator recovery and authority hardening**

- [x] Offline sensitive backup/restore, WAL snapshots, identity/provider-state
  preservation, bounded/checksummed extraction, exclusive publication, and
  daemon/recovery state locking.
- [x] Failed first-Apply retry without a managed baseline; preserve secret
  markers and ownership guards, clear inherited destructive consent, and keep
  metadata on reconciliation.
- [x] Release fresh application placement only for proven pre-command SSH
  failures; stage/full-validate Compose and service env files before publication.
- [x] Admin-only credential/global-policy writes, editor/admin repository
  mutations, loopback-only unauthenticated listeners, and bounded/cancel-aware
  CLI waits.
- [x] Console mutation gates follow running manifest authority, including when
  the optional mirror repository is disabled.
- Verification: affected Go packages, Darwin recovery compilation, 111 frontend
  tests, warning-free Svelte check and successful UI build; actual console retry and
  live GitOps mutation gating; offline CLI restore booted with preserved TLS,
  identity and history. Real Compose 5.8 configuration passes validated staged
  env files and literal-dollar paths; no container rollout or live lab mutation.

**2026-11-27 — durable submissions and resumable deployment review**

- [x] Atomic Apply request ledger, canonical actor identity, read-only CLI/API
  recovery and retained bindings after operation-history pruning; conflicting
  reuse never submits another operation.
- [x] Controller/principal-bound Jellyfin reviews survive reload without
  resubmission, restored consent or cached readiness. Lost acknowledgements are
  observed; explicit terminal retries get fresh review and a new request ID.
- [x] Offline recovery accepts exact known historical SQLite schemas without
  modifying the source; normal startup upgrades the restored database.
- [x] Single-resource parsing rejects extra YAML documents; stream parsing uses
  YAML document boundaries rather than textual separator splitting.
- Verification: focused affected Go checks, 167 frontend tests, clean Svelte
  diagnostics and successful UI build. Authenticated isolated console/CLI proofs
  cover dropped acknowledgements, reload, explicit retry, pruned request bindings
  and controller restart; a schema-14 archive boots at schema 15 with its actual
  persisted identity. No live guest deployment, playback or public exposure.

**2026-11-27 — native operator preflight and runtime inspection**

- [x] `ctl preview` uses live controller validation and reports explicit intent,
  metadata changes, live drift, child actions and unapproved gates; invalid
  previews retain machine-readable diagnostics and exit nonzero.
- [x] `ctl action list/run` exposes typed runtime actions and protected downloads,
  with explicit provider selection, secret-safe parameter files, no implicit
  payload printing, no overwrite-before-invoke and no automatic retry.
- [x] Metadata-only edits/clears are updates in controller, CLI and console
  previews; desired YAML omits observed ownership references while edit guards
  remain intact. Failed export cleanup cannot remove another writer's file.
- Verification: focused CLI/controller Go checks, frontend suite and targeted
  ownership regressions, clean Svelte diagnostics and successful UI build.
  Actual binaries exercised YAML/CUE preflight, validation failure, action
  discovery and private/raw download safety against an authenticated isolated
  controller. Actual browser form edits showed metadata-only review with no
  Apply/Delete or persisted intent changes. No live homelab mutation.

**2026-11-27 — provider-independent control-plane overview**

- [x] One read-only SQLite snapshot exposes saved inventory, exact root-request
  totals and bounded active/latest-unsuccessful lists without decoding payloads
  or observing providers. Latest admission supersedes historical failures even
  when timestamps skew; child steps never double-count.
- [x] Console overview and sidebar share cancellable metadata polling instead of
  per-kind provider/SSH scans. Unregistered saved kinds remain visible;
  observation-only kinds have no misleading managed badge. Failures show unknown
  counts or explicitly stale snapshots, not an empty/healthy lab.
- [x] `ctl overview` uses the same viewer-accessible API. Focused inspection loads
  retained operations outside the live window; global activity uses exact root
  totals, not a truncated child-heavy cache.
- Verification: focused overview/CLI/schema/gateway Go checks, 185 frontend tests,
  clean Svelte diagnostics and successful UI build. Actual empty-daemon and
  authenticated viewer CLI/browser proofs cover explicit zeros, capped lists,
  historical inspection, HTTP outage/cold reload/recovery and zero provider
  Get/List calls. No live homelab mutation or readiness claim.

**2026-11-27 — inspect saved intent through provider outages**

- [x] Viewer-accessible saved inventory reads use SQLite only: metadata-only
  lists and raw desired declarations with provenance and unresolved markers.
  Existing live Get/List semantics remain strict; unregistered providers do not
  erase saved resources.
- [x] Console lists retain saved rows through failed, omitted and deleted live
  observations. Detail keeps desired YAML/downloads and read-only history while
  disabling mutations and clearing stale readiness, topology and action forms.
  Route changes, logout and revoked authorization reject late inspection data.
- [x] `ctl get --saved` exposes the same separation: metadata inventory without
  a name, replayable desired JSON/YAML with a name; no inferred live authority.
- Verification: focused storage/inventory/gateway/CLI Go checks, 221 frontend
  tests, clean Svelte diagnostics and successful production build. Actual viewer
  CLI and admin browser proofs exercised unavailable/missing/unregistered
  providers, healthy recovery then renewed outage, exact desired YAML download
  and disabled stale mutation controls. Three desired records remained intact,
  with zero operations or provider mutations. No live homelab changes.

**2026-11-27 — durable deletion and explicit recovery**

- [x] Delete shares Apply's atomic request ledger with an action-separated target
  fingerprint and canonical actor. Exact replay returns its original operation
  before mutable admission checks, including after deletion, replacement,
  controller restart or provider removal. Pruned bindings remain reserved.
- [x] CLI Delete generates/accepts request IDs, requires advertised support,
  checks acknowledgements and exposes read-only lost-response recovery. It never
  silently falls back to unkeyed deletion or automatically chooses another key.
- [x] Console delete-attempt metadata survives tab reload, bound to controller,
  principal and target. Recovery works without saved/live state; failures stay
  visible. Explicit new attempts reverify terminal outcomes and fresh observation,
  require new typed consent and persist a new identity before mutation.
- [x] Detail refreshes coalesced saved intent independently of observation, so
  successful deletion removes the old declaration instead of exporting stale YAML.
- Verification: focused operations/server/CLI Go checks, frontend regressions
  (including corrected isolated storage-failure cases), clean Svelte diagnostics
  and production build. Actual authenticated CLI/browser proofs covered tracked
  replacement replay, restart, viewer lookup, a genuinely dropped Delete response,
  reload without resubmission, terminal recovery, canceled/newly confirmed retry
  and principal isolation. All provider work was isolated fixture state; no live
  homelab infrastructure changed.

**2026-11-27 — recoverable Apply across the console**

- [x] Resource create/update and template starters use bound durable Apply
  attempts, capability/acknowledgement checks and explicit read-only recovery.
  Browser storage contains identity metadata only, never draft manifests,
  parameters, credentials, destructive flags or consent.
- [x] Reload preserves the submitted target independently of current defaults.
  Acknowledgement no longer updates the baseline or triggers delayed navigation;
  confirmed terminal outcomes permit an explicitly refreshed review and new key.
- [x] Manual Reconcile opens the same editor preview/review path instead of an
  unkeyed Apply. First-create retries without a baseline remain create-only.
  Route/session/schema/preview leases reject stale asynchronous work.
- Verification: frontend regression coverage and focused corrected-case checks,
  clean Svelte diagnostics and production build. Actual authenticated browser
  proof exercised reviewed reconciliation with zero submission, exact form
  updates preserving metadata/inline credentials, editor/template acknowledgements
  genuinely lost after admission, reload/recovery without resubmission, fresh-key
  review, blank restored parameters, operation inspection and principal isolation.
  Exactly three explicit keyed fixture operations ran; no live homelab changes
  or physical application-readiness claim.

**Verified native Proxmox transport (2026-11-27):**

- [x] Native Proxmox verifies HTTPS certificates and hostnames by default, with
  per-context controller/plugin-host `caFile` bundles augmenting system roots.
  Explicit `insecureSkipVerify` is HTTPS-only, mutually exclusive with a CA
  bundle, and never a fallback. HTTP, unsafe endpoints, malformed/missing CA
  bundles and API redirects fail closed; constructor failures stop startup.
- [x] Providers exposes saved certificate policy, private-CA configuration and
  explicit insecure risk. Omitted API trust fields preserve existing settings;
  explicit clearing is supported. Trust edits preserve file-backed credentials
  and sibling contexts, remain admin-only and require restart.
- [x] `ctl discover --test` exits nonzero on a disconnected result while retaining
  table/JSON/YAML output; connection diagnostics mention certificate trust
  without exposing upstream credential-bearing errors.
- Verification: focused native-client, handler, provider, configuration, server,
  registry, migration-adoption and CLI checks passed; the standalone plugin
  compiled. Eight mounted Providers tests, clean Svelte diagnostics and the
  production UI build passed. Actual console/CLI proof against an isolated
  native Proxmox simulator rejected untrusted TLS before authenticated HTTP,
  saved a private CA while preserving file-backed credentials, remained blocked
  before restart, then authenticated read-only discovery after restart. Only
  provider GETs occurred; no live homelab changes or hardware-readiness claim.
- Upgrade: self-signed installations that depended on the former silent bypass
  must configure trusted CA material or explicitly accept insecure HTTPS.

**Actionable read-only connection diagnostics (2026-11-27):**

- [x] Connection tests expose safe `failureCode` categories and specific next
  steps for certificate trust/names/validity, TLS negotiation, authentication,
  read permissions, DNS/reachability/timeouts, redirects, API routing, limits and
  provider availability. Classification uses typed causes and HTTP status, never
  upstream error-text matching or forwarding response bodies/certificate data.
- [x] Console failures remain local to each context and display the safe code
  beside the next step. Healthy contexts discover independently; failed contexts
  are not rendered as empty inventory. Successful explicit retests clear old
  failure codes. CLI table/JSON/YAML preserve categories with nonzero failure
  exits; success omits the failure code.
- Verification: native-client checks, 19 wrapped-cause/redaction cases, eight
  real native TLS/HTTP outcomes, six CLI output/exit cases and three mounted
  console tests passed. Svelte diagnostics and the production build passed.
  Actual CLI/browser proof against six isolated native contexts distinguished
  five failures from healthy discovery without leaking provider bodies/tokens.
  Only GETs occurred, untrusted TLS received no authenticated HTTP, redirects
  were not followed, and SQLite retained zero operations/desired manifests.
  No live homelab changes or physical readiness claim.

**Fingerprint-bound adoption and fresh discovery consent (2026-11-27):**

- [x] Plain-manifest adoption requires an explicitly reviewed discovery
  fingerprint (`expected_identity`, CLI `--expected-identity`). Empty/blank
  preconditions fail before provider reads; live replacement or placement
  mismatch fails before tracking, binding or projection writes. Bundle identity
  remains authoritative; contradictory overrides are rejected.
- [x] Console adoption submits exactly the reviewed fingerprint and desired
  manifest. Retesting a context invalidates its own inventory/count/review and
  consent, not unrelated contexts. Rejected adoption requires new discovery.
  Ownership handlers check current authority and current inventory synchronously,
  including tracked-identity confirmation.
- [x] Session/principal/role or ownership-authority changes clear private reviews
  and migration bundles. Teardown aborts waiting; old results cannot restore
  inventory, expose a late private file, sign out a new principal, or navigate
  after an obsolete acknowledgement. Bundle destination changes reset consent;
  explicit local clearing is available. Canceling cannot undo accepted tracking.
- Verification: focused Go admission/CLI regressions passed, including real
  Proxmox TLS decoding, SQLite/projection/binding non-mutation on rejection and
  explicit refreshed adoption. Mounted discovery regressions and corrected
  bundle-case checks passed; Svelte diagnostics and production builds passed.
  Actual CLI/browser proof rejected a same-name/node/VMID replacement with a new
  UUID and zero saved tracking, then adopted only after rediscovery/new consent.
  A real private export, destination dropdown/consent reset, local bundle clear
  and sign-out teardown were exercised in Chromium (happy-dom lacks option
  `:checked` support). Exactly one manifest/binding/projection was retained;
  no Apply/Delete operations or provider writes, and no live homelab changes.
- Upgrade: older unguarded plain-adoption clients must be updated; no automatic
  latest-fingerprint lookup or identity fallback is provided.

**Saved-inventory Jellyfin guest selection (2026-11-27):**

- [x] The guided existing-guest selector reads saved VM metadata, not live
  whole-lab VM listings. Provider contexts for new provisioning load
  independently; one metadata/context failure does not erase the other path.
  Saved choices explicitly convey no live/GPU/SSH/application readiness.
- [x] Missing snapshots are unavailable, not empty inventory. Explicit saved
  refresh clears prior guest selection and consent. Preparation requires a
  successful saved snapshot and selected name, or an active new-VM context.
  Pending metadata requests are aborted/ignored on teardown and authorization
  loss ends the session; no provider-scan fallback or automatic Apply exists.
- Verification: nine mounted wizard regressions passed, with clean Svelte
  diagnostics and a production build. Actual authenticated browser proof used
  real SQLite, native Proxmox, application provider and dispatcher wiring with
  one unavailable context. Wizard open/refresh made zero provider requests;
  healthy guest preview resolved only its bound VM, while selecting the
  unavailable guest blocked preview/Apply and kept declarations downloadable.
  Refresh cleared choice/consent. Only provider GETs occurred, with no submitted
  operations, application locators, SSH execution or live homelab changes.
  No GPU, media playback or physical application-readiness claim.

**Visible blocked guided-preview diagnostics (2026-11-27):**

- [x] Guided reviews preserve schema and controller preview failures as transient
  inspection data, including failures from the final pre-submission check.
  Field-only errors and missing/unsafe operations block Apply even when another
  response field suggests `create`; no new request identity is allocated.
- [x] The console labels blocked previews, displays field paths and remaining
  dependency/global errors without duplicate messages, and hides consent prompts
  until a valid fresh review exists. Repair replaces obsolete diagnostics and
  requires renewed consent. Accepted work/uncertain request identities remain
  unchanged; diagnostics are never saved as recovery or readiness evidence.
- Verification: focused review-engine regressions and all 13 mounted wizard
  cases passed; Svelte diagnostics and the production build passed. Actual
  Chromium proof used real native Proxmox, app provider, SQLite and dispatcher
  wiring to expose an initial guest-read failure, repair/refresh it, and then
  reject a newly unavailable guest during the final Apply precheck. Detailed
  diagnostics remained visible, no request was admitted, and reload offered
  declaration recovery without restoring diagnostic/consent authority. Provider
  requests were GET-only; zero operations/application locators, no SSH execution
  or live homelab changes. No physical application-readiness claim.

**Safe, path-attributed reference failures (2026-11-27):**

- [x] Reference failures retain typed causes internally while public messages
  expose only the declared target/output, destination path and static guidance.
  Missing targets (including nil provider results), unavailable outputs and
  malformed markers fail safely; nested array and escaped-key paths are retained.
  Successful traversal does not compute diagnostic paths.
- [x] Preview field diagnostics include optional, extensible failure codes.
  Typed TLS/authentication/permission/network/HTTP causes share connection-test
  categories; unknown private failures fail closed. Guided, template and editor
  surfaces show codes/paths without enabling invalid Apply.
- Verification: resolver and focused native-server checks passed, along with
  63 mounted console cases, Svelte diagnostics and the production build.
  Chromium verified readable blocked-review diagnostics against a real native
  Proxmox/app-provider/SQLite/dispatcher fixture whose HTTPS response echoed its
  generated API token and a credential-bearing URL. Viewer CLI preview exited
  nonzero without admitting work; an explicitly submitted isolated create-only
  operation failed during reference resolution and exposed no upstream private
  details in CLI output, SQLite errors or viewer history. Preview/browser
  diagnostics and browser storage were likewise clean. All provider requests
  were GET-only; no application locator/desired state, SSH execution or live
  homelab changes. No physical application-readiness claim.

**Honest independent application readiness (2026-11-27):**

- [x] Per-check evidence now has one canonical `state`: `ready`, `not_ready`,
  `unknown` or `not_configured`. Guest-unavailable dependent probes and
  malformed/incomplete container observations are unknown; valid empty container
  inventory is not ready. Absent optional public exposure is neutral, while a
  configured public probe remains independent of guest access and gates readiness.
- [x] Resource details and guided reviews share strict state parsing and badge
  labels. Only observed success is green; unsupported/malformed/obsolete evidence
  is unknown. Aggregate `status.ready` remains boolean and required failed/unknown
  evidence still blocks guided completion/publication. The old per-check boolean
  is removed; structured-output consumers must migrate with the controller/UI.
- Verification: application-provider package checks and 28 focused mounted/helper
  console cases passed; Svelte reported zero errors/warnings and the production
  build passed. Actual built-console Chromium and viewer CLI inspection used
  native app-provider, SQLite, TLS/gRPC and verified local SSH transport with
  simulated probe responses. Guest authentication failure, GPU failure, invalid
  container output, empty containers and a healthy private app retained distinct
  evidence and aggregate states. No operation was admitted; fixture intent and
  locator counts were unchanged. The SSH simulator executed no guest shell
  commands. No live homelab mutation, real GPU/media or playback acceptance.

**Provider-labeled runtime action review (2026-11-27):**

- [x] Native application, Proxmox and k3s action descriptors provide truthful
  display labels and effect descriptions. Stable action IDs and execution stay
  unchanged; API/CLI listings expose optional labels without using them as IDs.
  Application restart/stop no longer inherit k3s/VM-power-off wording.
- [x] Every console runtime action, including parameterless and download actions,
  opens one explicit target/action/parameter review before invocation. Cancel
  sends nothing; required values, duplicate submission, stale observations,
  route changes and session changes fail closed. Late prior-session results
  cannot open private links or expire a replacement session. Reviews are transient
  interaction safety, not durable request identities or a new authorization boundary.
- Verification: focused provider/identity/k3s/CLI checks and mounted detail/
  deletion regressions passed, including required boolean/default handling.
  Svelte reported zero errors/warnings and the production build passed. Actual
  built-console Chromium and native viewer CLI discovery distinguished Jellyfin,
  VM-force-stop and k3s labels. Restart/download review and cancellation admitted
  no invocation; observation refresh revoked consent. Explicit Run produced
  exactly one runtime RPC and one native application restart request through
  verified local SSH. The SSH simulator executed no shell commands; desired and
  locator row fingerprints stayed unchanged, with zero durable operations.
  No live homelab mutation, guest restart or hardware/playback acceptance.

**Same-instance public Jellyfin readiness (2026-11-27):**

- [x] Public Jellyfin readiness requires bounded JSON system information,
  completed onboarding and the same server identity freshly observed through
  verified guest SSH. HTTP 200 login portals, wrong instances, malformed/oversized
  responses and unfinished onboarding are not ready. Valid public information
  without a guest-side identity is unknown and still blocks aggregate readiness.
- [x] Public probes send no credentials/cookies, reject redirects and preserve
  HTTPS verification. IDs and response bodies never enter public diagnostics or
  persisted intent/placement; private applications avoid the additional identity
  work. Generic Compose public HTTP checks retain their existing contract.
- Verification: application-provider package checks passed, including semantic
  matching, bounded parsing, TLS/cancellation, redaction, independent public
  probing and unchanged locator state. Actual viewer CLI and built-console
  Chromium exercised HTTP 200 portal, wrong-instance, unavailable-guest,
  unfinished-onboarding and matching-instance cases with native provider,
  TLS/gRPC, verified SSH and public HTTPS loopback fixtures. The native read-only
  curl/Python JSON probe ran against fixture endpoints; other guest/GPU/media
  checks were simulated. No public credentials, durable operations or changed
  desired/locator fingerprints. No live homelab, tunnel/DNS, GPU or playback
  acceptance; matching public identity is not access-policy proof.

**Explicit per-resource CLI health checks (2026-11-27):**

- [x] `ctl health KIND NAME --api-version API` performs one live named Get with
  viewer access and a bounded timeout. It never polls, retries, applies, invokes
  actions or substitutes saved intent. Zero exit requires explicit boolean
  readiness with no failed/unknown evidence; phase/running labels, malformed or
  obsolete checks cannot invent readiness. Optional unconfigured checks are neutral.
- [x] Table/JSON/YAML preserve repair diagnostics on non-ready exits. Structured
  output projects identity and normalized health only, omitting specs, annotations,
  applied intent and unrelated status. Read/protocol/output errors fail closed;
  raw upstream read errors are not forwarded. Provider health messages still
  require sensitive-output handling.
- Verification: focused CLI regressions passed for aggregate/check disagreement,
  unknown evidence, projection privacy, structured diagnostics, identity mismatch,
  private read failures, cancellation, output failure and explicit target/deadline.
  The actual binary discovered the command and exercised healthy, HTTP-failed,
  malformed-container, stopped-container and SSH-unavailable scenarios against
  a native app-provider/SQLite/TLS controller as a viewer, over verified local SSH
  with simulated guest responses. Healthy exit was zero; each unhealthy exit
  retained diagnostics and was nonzero. Existing Get inspection still succeeded
  for an unready app. Intent/locator fingerprints were unchanged; zero durable
  operations and no guest command execution or live homelab mutation. No hardware,
  GPU, media or playback acceptance.

**Actionable guided prerequisite blockers (2026-11-27):**

- [x] Later deployment steps identify the exact prerequisite and distinguish
  unverified operations, unavailable observations, changed baselines and unproven
  application readiness. Matching application baselines expose normalized live
  checks, not specs or unrelated status. Private read failures are not repeated.
- [x] Direct resource inspection and explicit prerequisite recheck support repair
  without resubmitting accepted work. Diagnostics are transient; rechecks clear
  stale evidence and consent before obtaining a fresh preview. Publication remains
  blocked until readiness, unchanged intent and fresh authorization are established.
- [x] Guided baseline comparisons normalize protobuf-empty metadata collections,
  fixing recovery of real controller responses without ignoring nonempty label,
  annotation or ownership changes.
- Verification: focused engine/mounted-wizard regressions, frontend typecheck and
  production build passed. The actual console used the real SQLite controller,
  durable admission, dispatcher, refs, secrets and auth with isolated simulated
  providers. Its original successful application request survived reload and
  inspection; a post-preview GPU failure blocked the final publication submission.
  Unavailable reads exposed no private upstream text or invented checks. Repair
  restored a fresh preview with all three consent controls unchecked. SQLite and
  provider audit retained one successful application Apply, no route/DNS operation
  and no replacement request. No live homelab mutation or hardware acceptance.

**Consistent console application readiness (2026-11-27):**

- [x] Lists, resource detail, composed-child summaries and guided deployment gates
  share one strict application-readiness rule matching `ctl health`. Explicit
  boolean readiness is required; failed checks are decisive, unknown/malformed
  evidence cannot be green, and optional unconfigured checks remain neutral.
  Lifecycle phase labels and positive aggregates cannot override contrary evidence.
- [x] Current-step advancement, completion and final publication rechecks use
  that rule without new provider reads, scans, retries or mutations. Repair and
  independent resource lifecycle controls remain available.
- Verification: 191 focused health, list, detail and guided-recovery cases,
  frontend typecheck and production build passed. The actual console ran against
  a real SQLite/auth/admission/dispatcher controller with isolated vendor
  simulators. Failed/unknown GPU evidence defeated `phase: ready` plus `ready: true`
  in list/detail badges and deployment gates. Current work could not advance;
  later publication was blocked at final submission. Repair restored a fresh
  preview with all three consents unchecked and the original accepted request
  unchanged. SQLite/provider audit showed one application Apply, no route/DNS
  operation and no duplicate mutation. No live homelab or hardware acceptance.

**Runtime-verified Jellyfin media readiness (2026-11-27):**

- [x] Media health retains guest CIFS/share/read-only/access checks and now reads
  actual container mounts rather than trusting Compose intent. `/media` must be
  a read-only bind of the selected NAS directory, without nested overrides.
  UID-1000 read/traverse tests target the same inspected full container ID, not
  a newly resolved service. No media write, remount or restart is performed.
- [x] Wrong sources, writable/absent bindings, overrides and denied access block
  readiness; unavailable, incomplete or ambiguous runtime metadata remains unknown.
  Health output omits raw metadata, container IDs and private probe errors.
- Verification: regressions first reproduced false-ready writable/wrong-source
  bindings. The native application-provider package passed, covering binding,
  subdirectory, permission, identity, malformed evidence and persistence/privacy
  cases. The actual CLI used viewer access to a native-provider SQLite/TLS
  controller over verified local SSH with simulated guest responses. Healthy and
  repaired media exited zero; writable, wrong-source, missing read-only metadata
  and inaccessible container media retained diagnostics and exited nonzero.
  Unhealthy resources remained inspectable. Intent/locator fingerprints were
  unchanged, zero durable operations were admitted, and audit confirmed probes
  stayed bound to inspected IDs. No guest command execution, live homelab
  mutation, real NAS/Docker/GPU validation or playback acceptance.

**Portable per-stage deployment exports (2026-11-27):**

- [x] Guided and saved reviews export standard ZIPs with ordered single-resource
  YAML files instead of one CLI-incompatible YAML stream. Current stages are also
  downloadable individually, including during blocked review. Initial/final
  application versions have distinct stage filenames rather than overwriting
  one another. Archive paths are flat and independent of resource names.
- [x] Canonical desired serialization preserves metadata, Unicode and unresolved
  reference/secret markers, excluding ownership, observed evidence, request
  identities and inherited request consent. Exports neither resume nor submit;
  staged sequencing and private/non-watched extraction are explicit.
- Verification: 24 focused export/wizard cases, frontend typecheck and production
  build passed. Actual browser ZIP/YAML downloads worked during blocked recovery
  preflight and from a saved review before Resume. Independent ZIP/CRC checks
  verified ordered, distinct application versions, Unicode and markers. The
  actual CLI successfully previewed the downloaded YAML against an isolated
  SQLite/TLS controller with simulated provider reads. Saved review stayed
  unchanged; zero operations/provider mutations and no live homelab changes.

**Independent context discovery in the console (2026-11-27):**

- [x] Each Proxmox connection has a viewer-accessible **Discover VMs** action,
  using a fresh connection test and the existing context-scoped inventory API.
  Unrelated endpoints are untouched; all-context discovery remains explicit.
- [x] Refresh invalidates only the selected snapshot and consent before I/O,
  preserving independent inventory/reviews. Failed reads cannot invent an empty
  lab; only successful reads report zero VMs. Foreign-context responses are
  rejected, and stale-principal results cannot restore private evidence.
- Verification: 26 discovery/ownership regressions, frontend typecheck and
  production build passed. The actual console used viewer access to a real
  SQLite/TLS controller and native multi-context Proxmox provider with three
  simulated HTTPS endpoints, verified CAs/hostnames and fixture API tokens.
  Selecting one contacted only that endpoint. Native config-read failure cleared
  stale selected rows without losing another context's inventory/review;
  successful empty discovery reported zero and later recovery restored rows.
  An explicitly tested unavailable sibling received no inventory read. All
  Proxmox requests were GET; zero durable operations or saved tracking records.
  No live homelab mutation or hardware acceptance.

### Configurable guided VM sizing (2026-11-27)

- [x] New Jellyfin VMs expose CPU cores, memory in MiB and OS disk in GiB,
  retaining 4 / 4096 / 32 defaults. Invalid whole-number sizes stop preparation
  before preview or request admission. Existing guests are not resized.
- [x] Custom sizes survive the create-only VM declaration, saved review, explicit
  recovery and individual/staged manifest downloads. GPU/UEFI and guest setup
  remain intact. Capacity and template-disk requirements are explicit;
  preview is not a reservation or physical-capacity guarantee.
- Verification: 138 builder, review, export and wizard tests passed, with zero
  frontend typecheck errors/warnings and a successful production build.
  The actual console prepared a 6-core / 12288-MiB / 80-GiB VM against an isolated
  native controller/provider with a simulated verified-TLS Proxmox endpoint.
  Both HTTP preview requests retained those exact values. Reload retained the
  saved declaration, reset consent and disabled Apply. The downloaded ZIP's VM
  matched the individual YAML, which native CLI preview accepted for creation.
  All Proxmox requests were GET; zero durable operations or saved tracking
  records. No live provisioning, resizing or hardware/capacity acceptance.

### Reliable guest address selection (2026-11-27)

- [x] Guest-agent IPv4 selection matches authoritative Proxmox NIC MACs,
  excluding unrelated Docker/virtual interfaces and unusable addresses.
  Multiple distinct matching IPv4 addresses fail closed instead of depending
  on interface order; missing evidence leaves `status.ip` absent.
- [x] Native and legacy observation reuse the already-read VM configuration.
  Address waiting and plugin SSH access use the same selection contract.
  Multi-address application hosts require an explicit declaration and fresh
  reachability/SSH-trust verification; no automatic network repair occurs.
- Verification: reproduced the native provider returning Docker's `172.17.0.1`
  before the fix. Affected client, handler and native provider packages passed,
  including 18 selection cases and native/legacy consumer regressions; the
  separate plugin compute package compiled. Actual authenticated CLI Get against
  an isolated native TLS controller/provider selected `10.0.0.8` despite Docker
  being reported first, omitted IP under ambiguity, and recovered on a fresh read.
  All 12 Proxmox requests were GET; zero durable operations or saved tracking
  records. Simulated guest-agent responses only; no live guest/SSH acceptance.

### Actionable VM address diagnostics (2026-11-27)

- [x] Fresh native/legacy named VM reads expose `status.ipObservation` with
  available/unavailable state, stable reason code and static safe repair guidance.
  Stopped VMs, unavailable NIC evidence, agent read/decode failures, no usable IP
  and ambiguity are distinguishable without exposing upstream bodies or causes.
  Missing addresses remain absent; List adds no agent probes or observation claims.
- [x] VM details render address blockers and explicit reachability/SSH/service
  caveats. Missing, malformed, unfamiliar and stale evidence stays unknown.
  Observation failure, navigation and sign-out invalidate old address authority;
  recovery requires a fresh Get, never automatic network repair.
- Verification: affected Go client/resources/handler/native provider packages
  passed; the separate plugin compute package compiled. All 52 detail tests,
  warning-free frontend typecheck and production build passed. The actual
  authenticated console and CLI used an isolated SQLite/TLS controller/native
  provider and simulated verified-TLS Proxmox guest-agent responses. Ambiguity
  and a poisoned agent failure produced distinct safe guidance; provider outage
  cleared stale evidence and a fresh unique-address read restored only address
  evidence. All Proxmox requests were GET; no Apply/Delete/runtime request or
  durable operation, and the single seeded fixture intent count was unchanged.
  No live guest networking, SSH or playback acceptance.

### Guided VM address prerequisite recovery (2026-11-27)

- [x] Jellyfin application reviews and final submissions inspect only their
  referenced VM `status.ip` dependency and require current address evidence,
  sharing the same conservative interpretation as VM details. Already-verified
  prerequisite observations are reused rather than reread.
- [x] Address blockers identify and link to the selected VM, preserve safe
  diagnostics transiently, and recheck with a fresh preview and renewed consent.
  No request identity or Apply is admitted while blocked; accepted VM work is
  never retried. Read-only recovery of accepted applications remains available,
  and literal host declarations do not trigger unrelated VM reads.
- Verification: 94 review-engine and 52 detail tests passed; 27 wizard cases
  passed initially and the corrected pending-state assertion passed its targeted
  rerun. Frontend typecheck reported zero errors/warnings; production build passed.
  The actual console used an isolated SQLite/TLS controller, active dispatcher,
  native application/Proxmox providers and simulated verified-TLS guest-agent
  responses. It prepared an existing-guest review, inspected the linked VM,
  resumed unchanged intent, rechecked repaired address evidence through native
  application preview with consent reset, and blocked final admission after
  address loss. All Proxmox requests were GET; zero operations/provider state,
  with one unchanged seeded VM tracking record. No live guest or SSH mutation.

### Structured reference inspection (2026-11-27)

- [x] Known reference preview failures carry an optional complete declared
  resource triple and requested output, without provider observations or causes.
  Malformed, incomplete, untyped and unknown failure kinds remain fail-closed;
  old diagnostics and clients retain their existing path/code/message behavior.
- [x] Editor, template and guided preview diagnostics share inspection links,
  preserving field highlighting, deduplication and blocked Apply. Inspection
  opens in a separate no-opener tab to retain unsaved drafts. CLI tables and JSON
  expose the same declared target/output; invalid previews still exit nonzero.
- Verification: targeted Go server/reference and CLI preview checks passed;
  generated API bindings compiled. All 105 focused frontend tests, clean
  typecheck and production build passed, followed by a targeted draft-preserving
  link check/build. Actual native CLI table/JSON previews, disk-loaded CUE
  template and Monaco editor used an isolated SQLite/TLS controller and native
  application/Proxmox providers with simulated verified-TLS Proxmox responses.
  Missing output identified the exact VM; its link inspected that VM, parameter
  repair cleared old diagnostics, and new-tab inspection retained a nondefault
  unsaved draft with no opener access. All Proxmox requests were GET; zero
  operations/provider state and one unchanged seeded VM tracking count.
  No live infrastructure or SSH mutation.

The next product acceptance gate is the complete operator journey on real
hardware, including recovery, media playback and any approved public endpoint.
See [direction](docs/direction.md). Provider breadth is downstream of that gate.

**Proxmox VM observation correction (2026-10-08):** Get/List now decode numeric
configuration strings and observe native managed settings instead of partial
runtime inventory. Get/List/Watch and reconciliation share provider-owned drift
semantics: declared disk/NIC slots matched by name, equivalent sizes normalized,
creation/write-only inputs excluded, and read outages reported rather than
mistaken for deletion. Root/plugin tests and a read-only homelab Get/List smoke
on `dev-system` pass with zero drift; no VM configuration was changed.

## Homelab completion (COMPLETE — 2026-07-12)

Backend-vs-vision gap audit for running the full homelab through openctl
(GPU box for a local model / Ollama, two k3s clusters, self-hosted sites,
a DriftlessAF-style GitOps loop, internal services like media / Home
Assistant, Synology storage). The workload/deploy mechanism (HelmRelease /
Manifest / Platform / Argo aggregation), two-cluster support, DNS + Traefik
ingress, the unified cross-layer graph, and 5-min drift detection **already
exist**. These are the remaining gaps, tracked as targets and checked off as
they ship.

### A. GPU / local-model (Ollama) enablement
- [x] **A1 — Proxmox VM PCI/GPU passthrough.** `VMSpec.hostPCI[]` (device or
      resource-mapping id, `pcie`, `primaryGPU`/x-vga, `rombar`, `mdev`,
      `romfile`) → `hostpciN`; `cpu.type` (`host`) → `cpu`. Lets openctl hand a
      GPU to a VM it creates. CUE schema + unit tests (emit + round-trip).
- [x] **A2 — OVMF/UEFI completeness.** `VMSpec.efiDisk` (storage, `4m`/`2m`,
      preEnrolledKeys) → allocates `efidisk0`, so a `q35` + `ovmf` passthrough
      VM actually boots. Schema + tests.
- [x] **A3 — k3s node GPU request.** Per-pool `gpu` on control-plane / worker
      specs (`devices[]`, `efiStorage`, `cpuType`). A shared
      `resources.GPUForNode` + `ApplyGPUToVMSpec` stamps q35 + OVMF + efidisk +
      cpu host + hostpci onto that pool's node VMs — wired into BOTH the
      operative `create.go` path and the Plan/graph mirror. CUE `#GPU` +
      unit tests (parse, resolve, stamp, per-pool isolation).
- [x] **A4 — GPU workload enablement.** `nvidiaDevicePlugin` added to the
      opt-in Platform components (NVIDIA k8s-device-plugin chart) so
      `nvidia.com/gpu` is advertised on GPU nodes and workloads (e.g. Ollama,
      as a plain HelmRelease) can request one. Schema + unit test.

**Area A COMPLETE (A1–A4):** openctl can now build a GPU box end-to-end —
passthrough VM hardware (A1/A2) → k3s GPU worker pool (A3) → GPU scheduling
via the device plugin (A4). Real-hardware validation on the homelab GPU host
is a follow-up (config layers are unit-tested).

### B. GitOps-from-git (the DriftlessAF loop)
- [x] **B1 — Git-as-source pull loop.** `Repo.StartPeriodicPull` pulls the
      remote (`--ff-only`) on an interval and, when HEAD advances, calls
      `Watcher.Sync` (new full-dir reconcile that applies every changed
      manifest, reusing the fsnotify apply path). Closes the "commit to git →
      openctl brings it up" loop. Config: `manifests.gitops.pull.{enabled,
      interval}` (requires a remote + the watcher). Apply-only — repo-wide
      prune is B2. Tests: `Watcher.Sync` (changed-only) + a real-git pull loop
      (bare remote → new commit → reconcile fires).
- [x] **B2 — Declarative desired-set + repo-wide prune.** `manifests.Pruner`
      (opt-in `manifests.gitops.pull.prune`): after a pull, deletes managed
      resources whose file left the repo — the repo becomes the desired SET.
      Heavily guarded (deletes real infra): skips composite children (owner
      labels + operative `k3s.openctl.io/cluster` label — deleting the parent
      cascades), skips resources whose latest apply was cli/ui-sourced
      (provenance from the ops table), only considers resources with no file on
      disk. Wired after `Watcher.Sync` in the pull loop. Unit tests cover every
      guard branch. Default OFF.
- [x] **B3 — GitHub push webhook.** `server.GitOpsWebhook` — a POST-only,
      HMAC-SHA256-verified (`X-Hub-Signature-256`) endpoint on the HTTP gateway
      that triggers an immediate pull+reconcile (shared `Repo.PullAndReconcile`
      path with the ticker), so a git push converges without waiting for the
      interval. Config: `manifests.gitops.pull.webhook.{enabled, secret, path}`.
      Threaded through the gateway like the OIDC handler. Unit tests: valid/bad/
      missing signature, non-POST, unsigned mode, route mounting. (PR-based
      *change proposal* left to Argo per the design; openctl reconciles the
      infra layer it owns.)

**Area B COMPLETE (B1–B3):** git is now a first-class *source*, not just a
sink — remote commits pull → reconcile (B1), removed files prune with strong
guards (B2), and a push webhook converges immediately (B3). The DriftlessAF
loop for the infra layer is in place. All opt-in; defaults unchanged.

### C. Storage
- [x] **C1 — NFS-backed storage.** `nfsProvisioner` added to the opt-in
      Platform components (nfs-subdir-external-provisioner chart): a dynamic,
      NFS-backed StorageClass so stateful workloads (media, Home Assistant) get
      persistent volumes on request from a Synology share
      (`values.nfs.{server,path}`). Schema + unit test. (Chose the dynamic
      provisioner over a static PV kind — more reusable, matches the A4 shape.)

### D. Loose ends
- [x] **D1 — action-output → secret bridge.** New `action` `$secret` provider
      (`secrets.ActionProvider`): resolves a secret by running a resource
      action and returning its output — e.g. the Cloudflare Tunnel run token
      via `{$secret: {provider: action, key: ".../Tunnel/<n>#get-token"}}` →
      cloudflared wires up with no manual token copying. General (any action,
      field selector download|message|url), rides the dispatcher's git-safety
      discipline (only the raw marker persists). Unit-tested with a fake
      invoker (no Cloudflare account needed). k8s cloudflared docs updated.
      (Live tunnel metal-validation is still a separate user task.)

**Area D COMPLETE. ENTIRE "Homelab completion" roadmap done (A1–A4, B1–B3,
C1, D1 — PRs #131–#138).** openctl can now: build a GPU box for a local model,
reconcile the homelab from a git repo (pull/prune/webhook), provision
Synology-backed storage, and auto-wire a Cloudflare Tunnel token. Remaining is
metal validation on real hardware (GPU passthrough, live tunnel) — a hands-on
homelab task, not code.

## Homelab workloads (ACTIVE — 2026-07-13)

Gap analysis for deploying the target workload set — a few blogs / public
sites, the Driftless GitOps architecture, MinIO, Longhorn, Infisical,
Authentik, Jellyfin, Open WebUI, Ollama. **Most are stock Helm charts and
deploy TODAY** on the primitives already shipped (k3s cluster, HelmRelease /
Manifest, NFS provisioner + k3s built-in local-path storage, GPU passthrough +
device plugin, Traefik + Cloudflare Tunnel/DNS with the `$ref` cnameTarget
wiring). These targets close the remaining gaps. Only **E1** is a genuine
prerequisite (Longhorn); the rest are convenience + robustness.

### E. Node customization
- [x] **E1 — cloud-init `packages` + `runcmd`.** The Proxmox VM `cloudInit`
      spec now takes `packages: [...string]` (installed on first boot with a
      preceding index refresh — `package_update: true`) and `runcmd: [...string]`
      (first-boot commands, after the qemu-guest-agent enablement). Rendered
      into a **per-VM cloud-init vendor snippet** (`client.RenderVendorData` via
      `yaml.Marshal` so arbitrary commands escape safely) uploaded to snippets
      storage and attached via `cicustom vendor=` — Proxmox has no native `ci*`
      option for arbitrary packages, and vendor-data is additive (doesn't clobber
      the generated ciuser/sshkeys user-data that a `user=` snippet would). The
      no-packages path keeps the shared static qemu-agent snippet **byte-
      identical** (zero risk to the metal-validated QGA flow); the combined path
      folds the agent runcmd in so IP discovery still works. Also added the
      previously-undocumented `packageUpgrade` to the CUE schema. Unblocks F1
      (Longhorn needs `open-iscsi`). Tests: render (packages/runcmd ordering,
      omitempty, special-char round-trip), spec parse, and a handler wiring test
      asserting the per-VM upload + cicustom. *Metal validation (does open-iscsi
      actually install) is a homelab follow-up, like A1–A4.*
- [x] **E2 — k3s node-pool node prep.** The k3s Cluster spec now takes a
      per-pool `nodePrep: {packages, runcmd}` block (on control-plane and each
      worker pool), stamped onto that pool's node VMs' `cloudInit` (which the
      Proxmox provider renders via E1). Mirrors the GPU-per-pool shape from A3
      exactly: `NodePrepSpec` + `parseNodePrepSpec` + `NodePrepForNode(i,cpCount)`
      + `ApplyNodePrepToVMSpec` (writes into the existing `cloudInit` map,
      preserving user/sshKeys/ipConfig), wired into **both** VM-build paths
      (operative `create.go` + Plan mirror `cluster_plan.go`) via the shared
      helper. `#NodePrep` CUE def on both pools. So a worker pool installs its
      own host deps — e.g. `open-iscsi` for a Longhorn storage pool. Tests:
      parse+resolve across the flat node ordering, apply-into-cloudInit
      (nil/empty no-op, preserves siblings), and an operative-path
      `GenerateDispatchRequests` test asserting only the target pool's VMs get
      the prereqs. **Makes F1 (Longhorn) usable.**

### F. Storage
- [x] **F1 — Longhorn Platform component.** `longhorn` added to the opt-in
      Platform set (chart `longhorn` from `charts.longhorn.io`, ns
      `longhorn-system`) — replicated block storage (RWO volumes with
      node-to-node replication + snapshots), the tier NFS/local-path don't
      cover. `#Platform.longhorn?` schema entry + unit test (chart/ns defaults,
      values thread-through). Every node needs `open-iscsi`: install it via a
      k3s worker pool's `nodePrep.packages` (**E2**, now shipped) — documented in
      both the component comment and schema — or Longhorn's own iscsi-installer
      DaemonSet as the interim fallback. Enabling is `platform.longhorn.enabled:
      true`.

### G. Public exposure
- [x] **G1 — expose-app convenience (TunnelRoute).** Decided **model C** (per
      the K5 homelab-PaaS scope — a real primitive, not just docs). A Tunnel's
      ingress is one ordered list, so managing it from N per-app resources would
      clobber (last-writer-wins). New **`TunnelRoute`** kind in the cloudflare
      provider contributes ONE host-scoped rule (`{tunnel, hostname, service,
      path?}`) to a named Tunnel via a **read-modify-write keyed by hostname**
      (`mergeIngressRule`/`removeIngressRule` — pure, keep a single trailing
      catch-all), so many apps share one tunnel, each owning its own resource;
      delete pulls just its rule. Get probes the live config for its hostname.
      Pair with the app's CNAME `DNSRecord` (`$ref` the Tunnel's cnameTarget,
      #139) — so "expose an app" is a self-contained per-app unit instead of
      hand-editing the shared Tunnel. `#TunnelRoute` schema; unit-tested against
      the fake CF API (aggregation: two routes coexist, delete leaves the other;
      upsert-by-hostname; catch-all invariant). Concurrency caveat (documented):
      routes to the *same* tunnel should apply serially (shared-config RMW).
      Not yet validated against a real Cloudflare account (needs a token).

### H. Integrations (optional — deploying the app works without these)
- [x] **H1 — Infisical `$secret` provider.** `secrets.InfisicalProvider`
      registers a self-hosted (or cloud) Infisical as a Tier-2 backend, mirroring
      the Vault provider (dependency-free net/http). Auth is either **Universal
      Auth** (machine identity: `clientId` + a client secret → short-lived access
      token) or a **static** service/access token; secrets are read via
      `GET /api/v3/secrets/raw/<name>?workspaceId&environment&secretPath`. Marker
      key grammar `[<secretPath>#]<secretName>` (path defaults to `/`); project +
      environment are fixed per named provider. Config: a `type: infisical` entry
      under `secrets.providers` (reuses `address`/`tokenSecret*`, adds
      `clientId`/`projectId`/`environment`). Only the resolved value is used
      transiently — never persisted. Unit-tested with a fake Infisical server
      (universal-auth + static-token happy paths, bad creds, 404, malformed key,
      through-resolver). Deploying Infisical itself is a plain HelmRelease (see
      the J1 examples pattern).
- [x] **H2 — Authentik as openctl SSO.** Already works, no new code: Authentik
      is an OIDC IdP; point `auth.oidc` at it (OIDC backend shipped #110).

### I. GitOps
- [x] **I1 — plan-on-PR.** A reusable GitHub Actions workflow template
      (`examples/gitops-pr-plan/`, kept out of `.github/workflows/` so it doesn't
      self-activate on openctl's own repo) that runs `openctl plan` (K7) on every
      PR touching manifests and posts the apply order + `$ref` dependency graph
      as a **sticky** PR comment — the PR-gated front half of the DriftlessAF
      loop (openctl reconciles on merge/webhook via B1–B3). Offline (no
      controller), self-contained (only `gh` + `pull-requests: write`), and a
      dependency **cycle** makes `openctl plan` exit non-zero → the check fails
      and blocks merge. README covers adoption. Per-resource dry-run **diffs**
      stay server-only (K7) and are intentionally out of scope for this offline
      preview.

### J. App catalog / examples
- [x] **J1 — example manifests** under `examples/homelab/` — the full stack
      end-to-end: a GPU-capable k3s `Cluster` (`.cue`, `openctl validate`-checked
      offline) with a GPU pool + a Longhorn-prepped storage pool (`nodePrep:
      open-iscsi`); a `Platform` (traefik/cloudflared/longhorn/nfs/nvidia + a
      generic `kube-prometheus-stack`); a Cloudflare `Tunnel` + `DNSRecord`s that
      `$ref` its `cnameTarget`; and `HelmRelease`s for Ollama+Open WebUI (GPU),
      Jellyfin (NFS), MinIO, Authentik (SSO). README walks the deploy-today path
      and the three wiring mechanisms (`$ref` outputs, `$secret` credentials,
      `nodePrep` prerequisites). Not a code gap; lowers activation energy. The
      `.cue` cluster validates against the compiled-in schema; the plugin-kind
      YAML is well-formed and schema-accurate.

## Architecture & consolidation (2026-07-13)

Health, debt, and direction items from an architecture review — worth banking
**before** piling on more workload features (E–J). The code is cohesive today
(features slot into stable seams — one `protocol.Resource` behind a uniform
`Provider`, `$ref`/`$secret` resolution centralized in the dispatcher), but
these are the corners where drift would start if it starts anywhere.

- [ ] **K1 — Unify the two k3s VM-build paths.** `pkg/k3s/cluster/create.go`
      `GenerateDispatchRequests` (the operative create path) and
      `internal/controller/providers/k3s/cluster_plan.go` `buildVMManifest`
      (the Plan/graph mirror) produce structurally-identical VM manifests but
      must be kept in sync **by hand** — a documented "keep these identical"
      that already bit the GPU-pool work (A3 edited both + factored a shared
      helper). Switch the operative create onto the Plan path (the long-intended
      unification) so there's one source of VM shape. **Known unpaid debt.**

- [x] **K2 — One GitOps source-of-truth model.** git-as-source (B1–B3) was
      layered on top of git-as-sink (disk mirror + push), leaving overlapping
      machinery — disk mirror, push, pull, watcher, prune, drift reconciler,
      webhook — with subtle interactions (startup reconcile *re-materializes*
      files that prune wants gone; `--ff-only` pull fights auto-commit-on-apply).
      Collapse into **two explicit, non-overlapping modes**: **mirror** (SQLite
      is truth, git is a read-only audit mirror — no pull/prune) and **gitops**
      (the repo is truth — pull/apply/prune; the controller does NOT auto-commit
      desired specs, and startup does NOT revive missing files). One config
      switch; only the machinery for the chosen mode runs.
      - [x] **Design doc — SHIPPED.** [docs/gitops-modes.md](docs/gitops-modes.md)
        fixes the invariants (exactly one mode; mirror never reads git; gitops
        never writes desired specs / never revives files; drift reconciler is
        mode-agnostic; prune trusts K3 provenance), the `manifests.mode:
        mirror|gitops` config + contradictory-combo rejection, back-compat
        (default `mirror`), a per-component code-reconciliation checklist, and a
        test plan. The two known conflicts are resolved by the invariants.
      - [x] **Code reconciliation.** Explicit validated mode, upstream remote,
        startup-mode branching, no gitops output commits/revival, mirror-only
        push and gitops-only pull, and repo-authority mutation guards. Real-git
        regression tests exercise pull/prune/restart without reviving files or
        creating commits that block fast-forward pulls.

- [x] **K3 — Make provenance explicit.** `applied_manifests` now carries a
      first-class `source` column (migration 0011). The dispatcher already
      attaches the op's source to the context before the manifest sink runs
      (`manifests.WithSource`); the store persists that value on every apply
      (`SaveWithRefsHash` reads `SourceFromContext`), and `ListAll` surfaces it
      as `Ref.Source`. The B2 Pruner's hand-managed guard reads the column
      directly — the fragile ops-table `SourceLookup` reconstruction (and its
      main.go closure) is **retired**, so provenance survives op GC. Empty
      source ("unknown", e.g. pre-migration rows) is not protected, preserving
      the prior behavior. Tests: source round-trip + in-place update
      (`TestSaveRecordsSourceFromContext`), all prune guards driven by the
      column (`TestPrunerGuards`), child guard independent of source. **Unblocks
      K2** (gitops mode needs reliable `source=git`).

- [x] **K4 — Generic Platform + deployment methods as providers — COMPLETE.**
      The intent for `Platform` is NOT a curated grab-bag of preferred charts but
      **generic support**, Terraform-provider style.
      - [x] **(a) Data-declared components — SHIPPED.** Platform now installs
        ANY chart with no code change via a generic `components: {<name>:
        {chart: {repo, name, version?}, namespace?, values?, wait?, enabled?}}`
        map (`enabled` defaults true; a generic name overrides a same-named
        preset). `traefik/cloudflared/argocd/nvidia/nfs/longhorn` are now
        explicitly **presets** — default chart coords layered on the generic
        path, not baked-in opinion. `enabledComponents` merges presets +
        generic deterministically; `#Platform.components?` schema. Tests: generic
        install, enabled:false + missing-chart skip, preset override, ordering.
      - [x] **(b) Deployment methods as providers — SHIPPED.** Added a
        **Kustomize** kind to plugins/k8s (alongside HelmRelease/Manifest/Argo),
        proving deployment *methods* are just kinds. `spec.files` is an in-memory
        kustomization tree rendered via `kustomize build`
        (`sigs.k8s.io/kustomize/api` krusty over an in-memory filesystem — no temp
        dirs, no network) into object YAML, then applied through the **shared**
        Manifest object-apply/get/delete/prune core (`applyObjectSet`/
        `getObjectSet` — a Kustomize is a Manifest whose content is computed).
        `#Kustomize` schema. Tests: render (transforms, overlay build-dir,
        invalid errors), `spec.files` parsing. Flux/others follow the same
        pattern as future kinds, no framework change. Bounded per K5 (homelab
        PaaS via methods-as-providers).

- [x] **K5 — Re-baseline the scope wedge (`direction.md`) — DECIDED: homelab
      PaaS.** The doc originally vetoed workloads/PaaS ("stop at cluster-Ready");
      the deployment model + homelab workloads crossed that line deliberately.
      **Decision (user, 2026-07): openctl IS a bounded homelab PaaS** — infra
      *and* the workloads a homelab runs on it, wired by `$ref`/`$secret`, bound
      to "what a home lab needs" (the "AWS console for homelab" target), NOT a
      general cloud PaaS. Deployment methods are providers (Helm/Manifest/
      Kustomize/Argo as kinds) so breadth stays in the ecosystem; the
      per-resource wedge (no global plan/state) still holds → PaaS-by-
      composition. Recorded in `direction.md` (scope bullet + Tier-3 note). This
      is the rule the next features check against — and it greenlights **K4(b)**
      (deployment-methods-as-providers) and **G1** as first-class, not
      "bounded convenience."

- [x] **K6 — Providers declare their status/outputs.** `status` was fully open
      (`status?: _`), so `$ref` targets like `status.outputs.kubeconfigPath`
      weren't discoverable or validatable. Kinds now declare an open, all-
      optional `status`/`outputs` block in their CUE schema (k3s Cluster,
      proxmox VM, cloudflare Tunnel), `schema.OutputsFor(apiVersion, kind)`
      enumerates them structured (path/type/doc), and `openctl explain
      <apiVersion> <kind>` prints "what you can `$ref`." Descriptive-only
      (never rejects a manifest or the provider's output). Flows through
      `GetSchema`/`GetFormSchema` to the UI for free. Follow-on: author-time
      `$ref` field-path validation against the declared status (reuse the same
      declaration). Think "typed status for a controller," not "Terraform
      outputs."

- [~] **K7 — Expose the scheduling DAG / plan-preview.** New **`openctl plan
      -f <files|dirs>`** (`internal/plan` + `internal/cli/plan.go`): loads a set
      of manifests (`.cue`/`.yaml`/`.yml`, dirs walked recursively), derives the
      cross-resource `$ref` dependency graph (via the same `refs.Collect`
      primitive the dispatcher uses, keyed on the full apiVersion|kind|name
      triple), topologically sorts it (Kahn) into **waves** — resources in a
      wave have no inter-dependency and can apply concurrently — prints each
      resource's direct deps (`← Kind/Name`), flags `$ref` targets **not** in the
      set (must already exist), and errors on a dependency cycle (naming the
      stuck resources). Offline: no controller connection. Validated by planning
      the shipped `examples/homelab/` set (11 resources → 2 waves). Unit-tested
      (chain/diamond/external/cycle/duplicate/full-triple-key + the batch
      loader + output). **Remaining:** per-resource dry-run **diff** (`--diff`)
      is server-only — it needs the controller's `DryRunApply` (drift vs stored
      last-applied + live provider Get) — and a batch RPC to expose the DAG to
      the UI. Pairs with I1 (plan-on-PR: render this preview on a PR).

The UI/controller feature build-out is essentially complete (all UI
phases + arch Phase 8 shipped). The next round is driven by the
strategic direction in [docs/direction.md](docs/direction.md) — go
**wide** (any-provider ecosystem) and **run-anywhere**, while preserving
the per-resource-independence wedge. Priority tiers (full rationale in
direction.md):

**Tier 1 — the spine (roughly in sequence):**

1. **External plugin protocol** — ✅ **shipped** (PRs #42–#45). The generic,
   reusable provider interface serialized as the v2 pluginproto protocol:
   protocol + SDK, external provider adapter + registry/config wiring,
   plugin-supplied CUE schemas, and the `plugins/example` reference
   provider. Author reference: [docs/plugin-protocol.md](docs/plugin-protocol.md).
   Shaped with the Terraform host as an explicit second consumer (opaque
   state/private blobs already carried on the wire).
2. **Terraform / OpenTofu provider host** — ✅ **shipped** — a second implementer of that
   interface; the breadth multiplier that unlocks the whole provider
   registry (AWS/GKE/…). Design + honest hard-parts analysis in
   [docs/plugin-architecture.md](docs/plugin-architecture.md).
   - *Prereq shipped:* the `provider_state` opaque store (migration 0009 +
     `internal/controller/providerstate`) — the TF host reuses it directly.
   - *Phase A shipped:* the transport — `internal/controller/providers/tfhost`
     launches a real tfplugin6 provider over HashiCorp go-plugin and fetches
     its schema (vendored stubs in `pkg/tfplugin6`, tested against the in-repo
     `plugins/tf-fake` provider — no external download needed).
   - *Adapter lifecycle shipped:* `internal/controller/providers/tfhost`
     now exposes a `providers.Provider` adapter for explicit Kind →
     Terraform type mappings: Apply→Plan+Apply, Get→Read, and
     Delete→Plan+Apply(null), threading opaque `DynamicValue` + private blobs
     through `provider_state`.
   - *Schema translation shipped:* mapped Terraform resource schemas generate
     standalone CUE and register through the existing external-schema path, so
     SchemaService/validation can see hosted Terraform kinds.
   - *Config/registration shipped:* controller config can now launch
     operator-configured Terraform provider binaries, pass provider-level
     config through `ConfigureProvider`, map openctl Kinds to Terraform
     resource types, register generated schemas, and reap hosted provider
     processes at shutdown.
3. **Run-anywhere: portable Linux daemon + `install --target ssh://`** — ✅
   **shipped** (PRs #47–#48). systemd support (user unit local + system unit
   remote) behind a `serviceManager` abstraction; `make build-controller-linux`
   static cross-compile; `install --target ssh://user@host` remote deploy.

**Tier 2 — natural follow-ons:** self-hosting bootstrap
(`install --target proxmox://`); multi-user auth (OIDC/RBAC, downstream
of adoption).

**Tier 3 — parked:** client-side CUE WASM validation. (Mobile layout,
formerly Tier 3, has shipped.) Workloads/PaaS is vetoed by scope.

**Cross-cutting:** test every capability against the wedge (no global
plan/state); harden the provider contract before the ecosystem widens.

- [x] **Provider conformance suite** (`internal/controller/providers/providertest`).
      A reusable `Suite` + `Capabilities` battery encoding the baseline
      `providers.Provider` contract once — Apply identity, Get-after-Apply
      round-trip, `*providers.NotFoundError` on missing Get, idempotent Delete,
      Delete-removes, List enumeration — with capability flags for legitimate
      variations (`SupportsList`, `NoOpOnExisting`). Self-tested for teeth (a
      compliant in-memory provider passes; deliberately-broken ones fail).
      **Bound to:** the external-plugin adapter (in-process pluginproto, the
      primary ecosystem-widening path), the Terraform host (tf-fake over
      subprocess, exercising `SupportsList=false`), and the compiled-in
      **proxmox VirtualMachine** provider (stateful in-memory fake Proxmox API,
      `NoOpOnExisting=true`) — so all three provider classes (compiled-in,
      external, TF host) are covered. Binding proxmox surfaced and fixed two
      contract gaps: (1) (#71) — `Apply` returned a nil `Resource` from the
      create/apply paths; it now reads the VM back and returns observed state,
      per the `Provider` interface doc. (2) — `applyVM`'s update behavior on an
      existing VM was first narrowed to a no-op (#73) and then, by product
      decision, reinstated as a **scoped in-place resize**: re-applying updates
      memory, CPU (cores/sockets), and disk **growth** in place (no recreate),
      rejects disk shrink, and leaves non-resizable fields (template, networks,
      cloud-init) to surface as drift. CONTROLLER.md updated accordingly; the
      conformance binding is now `NoOpOnExisting=false` (an identical re-apply is
      still effectively a no-op since Proxmox no-ops on unchanged config). **Composite k3s Cluster — resolved:** a
      composite provider is not atomic CRUD, so it doesn't fit the
      `providertest.Suite`; its contract is its `Plan()` (children carry owner
      refs, the child `$ref` graph is acyclic and self-contained so
      `operations.RunGraph` can schedule it, and Plan is deterministic). Those
      invariants are now pinned by `cluster_plan_contract_test.go`
      (`TestPlanChildGraphIsSchedulable`, `TestPlanIsDeterministic`) alongside
      the existing owner-label test. A shared composite harness is deferred
      until a second composite provider exists to justify the generality.

---

## Controller rollout — CONTROLLER.md

### Phases (complete)

- [x] **Phase 1** — Controller skeleton + auth + minimal CLI client
- [x] **Phase 2** — proxmox VirtualMachine provider compiled in
- [x] **Phase 3** — Async operations + persistence
- [x] **Phase 4** — k3s Cluster provider compiled in
- [x] **Phase 5** — Declarative reconciliation + drift surfacing
- [x] **Phase 6** — macOS LaunchAgent install/uninstall

### Followups (pending)

- [x] **Phase 4.5** — Parent-child operation rows (descriptive child
      ops: per-VM apply + k3s-install rows under the parent). True
      suspending-dispatcher orchestration deferred to arch Phase 9-10.
- [x] **Phase 4.5** — QGA-based IP discovery (polls VM provider's
      `status.ip` so `spec.network.staticIPs` is optional when the VM
      template has qemu-guest-agent).
- [x] **Phase 5.x** — Cluster apply count-up (new `Joiner` adds nodes
      to a live cluster, extending the existing CA bundle without
      rotating it).
- [x] **Phase 5.x** — In-place spec changes on existing children
      (destroy+recreate of a node whose cpu/memory drifted; one at a
      time, rejoined via the Joiner). Disk respec deferred — observed
      VM spec doesn't surface disk size.
- [x] **k3s multi-endpoint placement** (#64, #65). Spread cluster nodes
      across Proxmox hosts (per-pool `nodes` lists) and across separate
      Proxmox endpoints (per-pool `context` + a general `targets:
      [{context, node}]` list). Context routing lives inside the proxmox
      provider (`NewMulti(map[ctx]*Config, defaultCtx)`, `sync.Map`
      endpoint index); k3s just stamps `spec.context`/`spec.node` on each
      VM child. Scoped to endpoints sharing one L2 network — separate-L2
      spread (per-pool subnets, routable join URL, wireguard flannel) is a
      parked epic, scoped in
      [docs/k3s-separate-l2-spread.md](docs/k3s-separate-l2-spread.md)
      (routed-VLAN slice first; the networking gap, not orchestration).
      **Per-context networking landed and reachable** (#91 + follow-on):
      `network.perContext` (per-endpoint bridge + static-IP range) validates
      (CUE), parses (`ParseClusterSpec`), allocates each node's IP from its
      placement context's range (`AllocateIPs`, fail-fast on a missing block),
      and stamps the per-context bridge on each VM (`BridgeForContext` in
      `buildVMManifest`). Single-L2 path byte-identical. So a routed-VLAN
      cluster's VMs now land on the right subnet+bridge. **Remaining:** the
      pod-overlay/join layer for cross-subnet — `--node-external-ip` +
      (if needed) `wireguard-native` flannel via K3sNode `extraArgs`, and
      `routableIP` for non-routed separate sites; these are k3s-semantic details
      that need two-VLAN homelab validation to get right (server-vs-agent flag
      placement, vxlan-over-routed vs wireguard).
- [x] **Composite-apply dependency DAG** (#66). Ordering within a single
      composite `Apply` is now a real dependency graph
      (`operations.RunGraph`: topological execution + cycle detection),
      replacing hand-coded phase loops. Edges derive from `$ref`s between
      children (`RefChildEdges`) plus explicit barrier edges (CA bundle).
      Serial by default; `OPENCTL_APPLY_CONCURRENCY=N` runs independent
      children in parallel. See `DESIGN.md` §"Dependencies, Value-Passing
      & Ordering".
- [x] **Cross-op dependency scheduling** — implemented and **on by default**
      (2026-07-06). The dispatcher claims the whole pending batch and runs it
      through `operations.RunGraph`: independent ops run concurrently
      (`OPENCTL_CROSS_OP_CONCURRENCY`, default 4), dependent ops are ordered by
      their `$ref` edges (`crossOpEdges`, the op-level analog of
      `RefChildEdges`). Failure is isolated (a failed op doesn't stop
      independents; a dependent whose predecessor failed fails at ref
      resolution); a `$ref` cycle falls back to unordered scheduling so no op is
      left claimed-but-unrun. The two reopened locked decisions were verified
      *preserved, not loosened* before the flip: same-resource fail-fast is
      enforced at `Store.Submit` (a batch never holds two ops for one resource),
      and concurrent provider `Apply` on distinct resources was already the
      default path via the intra-composite DAG. `OPENCTL_CROSS_OP_SCHEDULING=0`
      is the escape hatch back to FIFO. Verified under `-race`. Design +
      verification: [docs/cross-op-scheduling.md](docs/cross-op-scheduling.md).

### Followups (post-Phase-6, parked)

- [x] External plugin protocol — shipped as the **v2 pluginproto**
      protocol (persistent process, id-correlated JSON-over-stdio, one-time
      configure, opaque state/private blobs) plus an external provider
      adapter, plugin-supplied CUE schemas, and the `plugins/example`
      reference provider. This is Tier 1 item 1; see
      [docs/plugin-protocol.md](docs/plugin-protocol.md) for the author
      reference and [docs/plugin-architecture.md](docs/plugin-architecture.md)
      for the design.
- [x] **Run-anywhere: Linux daemon** (Tier 1 item 3). Local install works on
      Linux (systemd user unit) via a `serviceManager` abstraction (launchd on
      macOS, systemd on Linux); `make build-controller-linux` cross-compiles a
      static ELF controller (CGO_ENABLED=0). **Remote deploy shipped:**
      `install --target ssh://user@host` cross-builds + SSHes the controller to
      a remote host and installs it as a **system** systemd service (reuses
      `pkg/k3s/ssh`; uploads binary + unit, `systemctl enable --now`). The
      orchestration is unit-tested against a fake SSH runner.
- [x] Proxmox bootstrap install (`openctl-controller install --target
      proxmox://homelab`). Target parsing, bootstrap VM manifest generation,
      VM create/poll through the Proxmox provider, then handoff to the SSH
      Linux installer. **Metal-validated on the homelab (2026-07-07):** with a
      static IP, `install --target proxmox://homelab?...&ip=…` created the VM,
      applied the static IP, waited for SSH, then deployed the cross-built
      Linux controller — the systemd `openctl-controller.service` came up
      **active** with :9444 (gRPC) + :9445 (UI) listening. Prereq:
      `make build-controller-linux` (the installer expects the pre-built
      `bin/openctl-controller-linux-amd64`, it doesn't cross-compile on the
      fly). **Known limitation found during validation:** DHCP mode
      (`ip` unset) times out on IP discovery because it relies on the
      qemu-guest-agent, and the QGA-install `cicustom` snippet silently
      no-ops when the disk storage is `local-lvm` (LVM storages can't hold
      `snippets` content). Use a static `ip=…` or a snippet-capable storage
      until the QGA-install path is hardened (follow-up below).
- [x] **Bootstrap QGA robustness (follow-up) — FIXED.** `EnsureQemuAgentSnippet`
      needed a `snippets`-capable storage; on a `local-lvm`-only node it
      no-op'd, so DHCP-mode bootstrap couldn't discover the VM's IP. *Earlier:*
      the DHCP IP-wait timeout fails with an **actionable** error naming the
      likely cause + the static-IP workaround. *Now the real fix:* the
      cloud-init snippet path **auto-selects a snippets-capable storage** —
      `client.PickSnippetsStorage` (pure, unit-tested) prefers the configured
      storage when it can hold snippets, else the node's first snippets-capable
      one; the handler resolves it via `ListNodeStorages` before uploading. So a
      node whose default/disk storage is LVM-only still gets its qemu-guest-agent
      (and E1 packages/runcmd) snippet on `local`. When a VM **explicitly**
      requested `packages`/`runcmd` and the node has **no** snippets-capable
      storage, create now **fails fast** with a clear error instead of producing
      a silently-broken node; the agent-only case still degrades gracefully.
      Also hardens the E1 per-VM vendor snippet, which shares this path.
- [x] **Bug: Cluster apply doesn't detect an out-of-band child-VM
      deletion — FIXED.** Surfaced 2026-07-07 recovering a k3s worker whose
      VM had been deleted outside openctl: Cluster `Get` reported `Ready`
      off its stale `children` list, and the verifying-trace cache further
      short-circuited re-applies. Two coordinated fixes: (1) `applyObserved
      Counts` now verifies each child VM actually exists on the provider
      (`vmChildExists` via the VM provider's Get — a definitive `NotFound`
      drops the child from the count so drift surfaces; a transient error is
      treated as "exists" to avoid fabricating drift); (2) the dispatcher
      **skips the verifying-trace cache for composite (`Planner`) providers**
      — a composite's convergence depends on children that drift
      independently of the manifest hash, so an input-hash cache can't
      capture it; a Cluster re-apply now always reconciles (its apply-existing
      path is idempotent, so a converged cluster is a fast no-op). Tests:
      `TestGetDetectsDeletedChildVM`, `TestVerifyingCacheSkippedForComposite`.
- [x] **Bug: Plan-based count-up breaks on legacy (pre-`K3sNode`)
      clusters — FIXED.** Existing-cluster converge goes through the Plan
      path, which pointed each new worker's join at `$ref(K3sNode/<cp>)`. A
      cluster created via the old inline path has no `K3sNode` resource for
      its CPs, so ref resolution failed (`K3sNode "dev-cp-0" not found`) and
      the worker VM was created but never joined. *Fix:* `setJoin` now
      checks whether the surviving CP has a `K3sNode` resource — if so it
      keeps the `$ref` (Plan/K3sNode clusters); if not (legacy), it resolves
      the join token + IP directly (CP IP from cluster-state endpoints, token
      via SSH `cat .../node-token` behind a testable `readCPNodeToken` seam)
      and sets **concrete** `joinFrom`/`joinURLFrom` values, which
      `applyK3sNode` already accepts as bare strings. Both the count-up and
      respec Plan paths use it. Tests: `TestSetJoin_UsesRefWhenK3sNodeExists`,
      `TestSetJoin_ConcreteForLegacyCP`.
- [x] Plugin-defined CLI subcommands (`openctl k3s logs/restart/upgrade`).
      Generic protocol + CLI registration shipped: plugins advertise typed
      subcommands in capabilities, and the CLI dispatches them with
      positional/flag values in `Request.Args`. The k3s plugin advertises and
      implements `logs` (fetch a node's k3s journal), `restart` (restart k3s
      on a node), and `upgrade` (binary-swap a node to a target k3s version:
      the agent downloads + sha256-verifies the release, atomically swaps the
      binary, and restarts). All run against the per-node agent client.
      Cluster-wide rolling upgrade (drain/cordon ordering) — **implemented and
      reachable** as the k3s Cluster `upgrade` action (no-drain, per
      [docs/k3s-rolling-upgrade.md](docs/k3s-rolling-upgrade.md)). Landed in
      four slices: orchestration core (#87, `cluster_upgrade.go` —
      CPs-serial-then-workers, idempotent-skip, health-gated halt); parameterized
      actions plumbing (#88, `InvokeAction` gains `parameters` +
      `ParameterizedActioner`); production agent upgrader (#89,
      `agentNodeUpgrader` over mTLS, unit-tested vs a fake agent); and the wiring
      (enumerate nodes from cluster state + cert bundle → `DoActionWithParams
      ("upgrade", {version})`). Invoke: `InvokeAction Cluster/<name> upgrade
      version=v1.30.5+k3s1`. Idempotent-skip is active — a version pre-pass
      queries each node so a re-run after a partial/halted upgrade skips nodes
      already at the target. **Remaining:** multi-node homelab validation (real
      k3s download + pod continuity — the one hardware gate); `--drain` stays an
      opt-in follow-on (needs a k8s client); UI action-param input is a small
      frontend follow-up.
- [x] Bug fix: the proxmox handler collapsed any `GetVM`/`GetNode`/
      `GetTemplate` error to NotFound — a network timeout produced a false
      "VM gone" result, and `applyVM` treated it as "doesn't exist" and
      cloned a duplicate. The client now returns a wrapped
      `client.ErrNotFound` sentinel only for a genuine miss; the handler
      branches on `errors.Is(..., ErrNotFound)` and surfaces transient
      failures as real errors so callers retry instead of recreating.

---

## Target architecture — docs/target-architecture.html

Speculative roadmap from the BSALC / Crossplane / BuildKit discussion.
The HTML doc is the long-form design; this section tracks what's been
delivered and what remains, and notes where the original plan has
evolved.

- [x] **Arch Phase 7** — Verifying-trace cache (per-resource v1: skip
      provider.Apply when manifest hash matches last success; calls
      provider.Get to populate result and marks op with a "cached"
      label). Parent-hash-aware (children's hashes folded into the
      parent hash) deferred until composite ops are reified.
- [x] **Arch Phase 8 (scoped)** — Owner-ref / children plumbing on the
      Resource proto, Registry.ChildrenOf + OwnerRefOf helpers, k3s
      Cluster implements ChildrenLister so Get/List/Watch return its
      VM children, child resources surface their owning Cluster via
      Metadata.OwnerRefs. Unblocked UI U3.3 deferred + U6.
- [x] **Arch Phase 8 (full)** — genuinely multi-session
      architectural lift. Steps 1–5 + the dispatcher refactor
      landed. Cluster.Apply's initial-create path now fans out
      through Plan → ChildDispatcher, giving each VM / K3sNode /
      AgentInstall its own resolve+cache+save pipeline. Homelab
      validation is complete: `validate-3` reached Ready after PRs
      #5–#9 fixed plan child normalization, cloud-init/k3s install
      hardening, SSH-drop recovery, nil-safe reconnect cleanup, local
      agent binary packaging, and Provisioning-stub resume. Retiring
      the imperative `applyExisting` branch remains a separate cleanup.
      Post-validation hardening: PRs #10 and #12 removed flaky
      operation-cache test submits under the race detector; PR #11
      kept UI resource watch streams alive across transient provider
      list failures — but over-corrected: it made a failing Watch
      retry *forever* server-side, so a permanently-unreachable
      provider (offline homelab Proxmox → `no route to host`) pinned
      its browser HTTP/1.1 connection + gateway gRPC stream open
      indefinitely. The UI nav opens one long-lived Watch per kind, so
      two dead Proxmox kinds exhausted the browser's ~6-per-origin
      connection pool and every other page hung. Fixed in
      `fix/watch-release-conn-on-outage`: Watch now tolerates a bounded
      burst of list failures (5 ticks ≈ 2.5s) then returns
      `Unavailable`, releasing the connection so the client's reconnect
      backoff takes over. Same PR adds a 5s TCP dial timeout to the
      Proxmox client so a black-holing host fails fast instead of
      hanging the full 60s request timeout.
      1. [x] **ResourceRef as spec-level primitive.** CUE `#Ref`
         helper in base.cue authors `{$ref: {apiVersion, kind,
         name, field?}}` markers. Server-side resolver
         (`internal/controller/refs`) walks specs pre-Apply,
         calls Registry.Get on each ref, substitutes the value
         (whole resource or dotted status/spec path). Wired into
         dispatcher.execute (before provider.Apply so providers
         see resolved values) and DryRunApply (so previews are
         accurate). Unresolvable refs → op fails with a specific
         "ref X/Y/Z: not found" message; DryRun surfaces it as a
         validation error rather than a 500.
      2. [x] **K3sNode resource + provider.** New kind that owns
         one k3s install on one node. `spec.vmRef` (whole-resource
         `#Ref` to a VM) + `spec.role` (server|agent) + `spec.joinFrom`
         + `spec.joinURLFrom` (for non-first nodes; resolve to another
         K3sNode's `status.nodeToken` / `status.vmIP`). Provider
         SSHes to the resolved VM IP, runs the appropriate k3s
         install command, captures nodeToken from the server (so
         later K3sNodes can resolve joinFrom refs against it), and
         saves the first server's kubeconfig at the standard path
         (so the existing get-kubeconfig action works for
         standalone K3sNode installs). State persisted at
         `~/.openctl/state/k3s-nodes/<name>.yaml`. Test coverage:
         parsing + install-command shape + state round-trip (7
         tests). Ships standalone-useful — users can author
         K3sNode manifests directly without going through the
         composite Cluster orchestration.
      3. [x] **AgentInstall as sibling.** One openctl-k3s-agent
         install per node as a first-class resource. `spec.vmRef`
         (`#Ref` to a VM) + `spec.clusterName` (names the existing
         k3s Cluster whose CA bundle backs this install) + `spec.ssh`.
         Provider loads the on-disk cert bundle from
         `~/.openctl/state/k3s/<cluster>/`, mints a server cert for
         the node if missing, SSH-installs the openctl-k3s-agent
         binary via the existing bootstrap.Installer, persists state
         at `~/.openctl/state/k3s-agent-installs/<name>.yaml`. Delete
         best-effort uninstalls the service + drops config. Runs
         alongside the Cluster's inline agent install today — a
         future step will wire the Cluster's Plan output through
         Apply, at which point the inline install goes away.
      4. [x] **Cluster.Plan capability** *(scoped)*. Introduces
         `providers.Planner` interface; k3s Cluster implements
         `Plan()` which returns the VirtualMachine + K3sNode +
         AgentInstall child manifests a Cluster expands to, with
         `$ref` pointers linking them (K3sNode joinFrom pointing at
         the first CP's status.nodeToken, AgentInstall vmRef pointing
         at its VM, owner labels for attribution). 9 tests cover
         single-CP, HA 3-CP, worker pools, static-IPs flow-through,
         version + extraArgs propagation. The dispatcher now consumes
         Plan output for initial Cluster create via `ChildDispatcher`;
         homelab validation covered the VM → K3sNode → AgentInstall
         flow end to end.
      5. [x] **Verifying-cache refs_hash extension.** Two-dimensional
         cache: `input_hash` (raw manifest — user intent) plus
         `refs_hash` (resolved $ref values — upstream state).
         Migration 0008 adds the column. Dispatcher now preserves
         the raw manifest through resolve/apply (fixing a latent bug
         where the stored `spec_json` held resolved values, losing
         `$ref` markers), computes both hashes, and requires BOTH to
         match for a cache hit. Otherwise the raw manifest looks
         identical while an upstream VM's IP silently changes, and
         we'd serve a stale cache. Store + DiskMirror gained
         `SaveWithRefsHash` / `LoadHashes`; old `Save` / `LoadHash`
         still work (they set/read empty refs_hash, which safely
         forces a miss). Test coverage: unchanged target → cache
         hit; changed target with same raw manifest → cache miss.

### Rescoped from Phase 9 / 10

Original Phases 9 (verifying-trace rebuilder) and 10 (continuous
reconcile) don't survive contact with what actually shipped and how
the tool ended up being used. Reasons:

- Phase 9's *per-resource* verifying cache is Phase 7, already done.
  The remaining refs_hash extension depends on Phase 7 the design
  doc (spec-level ResourceRef primitives), which is deferred behind
  the full Phase 8. Standalone Phase 9 has nothing to bite on.
- Phase 10's core mechanism — periodic drift check with per-resource
  state — is U8.3, already done. The delta is auto-remediation on
  top, which is a focused feature, not a phase.

Replaced with two smaller entries:

- [x] **Refs-cache extension** — Shipped as full-Phase-8 step 5;
      see the checklist above. Two-dimensional verifying-trace
      cache (input_hash + refs_hash), migration 0008.
- [x] **Opt-in auto-remediation** — opt-in per resource via
      `openctl.io/autoReconcile: true` annotation. When drift is
      detected on an annotated resource, the reconciler enqueues an
      Apply of the stored manifest with source="auto-reconcile" so
      the op history shows why it fired. Exponential-backoff
      throttling (30s → 1h) on repeated failure so a persistently-
      broken resource doesn't hammer the provider. Default off —
      unannotated resources continue to only log drift.

Open design questions captured in the HTML doc; revisit before
committing to any of these.

---

## UI rollout — UI.md

- [x] **Phase U1** — UI backend prerequisites complete (U1.1 Watch RPCs,
      U1.2 SchemaService, U1.3+U1.5 grpc-gateway REST + embed.FS UI
      asset hosting + session cookie middleware, U1.4 SessionService
      with sha256-stored session tokens). HTTP gateway listens on
      127.0.0.1:9445 alongside gRPC on 9444; UI placeholder page until
      Vite build lands. No frontend code yet.
- [x] **Phase U2** — Manifest store on disk + git sync.
      - [x] **U2.1** — Disk mirror (controller materializes desired state
            to `~/.openctl/manifests/<apiVersion>/<kind>/<name>.yaml`
            after every successful apply, removes on delete; atomic write
            via temp+rename; startup reconciliation re-materializes
            missing files, logs orphans without deleting; config schema
            in `manifests:` block).
      - [x] **U2.2** — Git integration. `manifests.git.enabled` opts in;
            controller runs `git init -b <branch>` on first start,
            commits each materialize/delete with `apply X/Y via CLI|UI`
            (source from gRPC metadata, stamped by HTTP gateway).
            Push modes: `onCommit` (default w/ remote), `periodic`
            (background ticker), `manual` (RPC only). `RepoService`
            RPC: GetStatus/Push/Pull. Push failures logged, never
            block apply.
- [x] **Phase U3** — UI shell + read-only views (Vite+Svelte skeleton,
      list/detail/op-history with live Watch streams, git status
      indicator).
      - [x] **U3.1** — Vite+Svelte+TS scaffold; embed pipeline (Vite →
            `internal/controller/server/uiassets/dist/` via
            `//go:embed all:uiassets/dist`); `make ui` install+build;
            login screen (root bearer → HttpOnly session cookie);
            WhoAmI confirms session; logout button + 401 → login.
      - [x] **U3.2** — Layout shell (header + left nav grouped by
            provider, main pane); hash router; kind catalogue with live
            counts (ListSchemas + parallel List fan-out); per-kind
            resource list with state + drift badges.
      - [x] **U3.3** — Resource detail (desired manifest / observed
            state / drift diff / last-applied timestamp). Proto: Get
            response gains `applied` + `applied_at`. Owner-ref +
            composite children tree shipped as a U3.3-deferred follow-up
            after arch Phase 8 (scoped) added the proto surface —
            Detail.svelte now renders an owner banner above the manifest
            panes for owned resources and a read-only children list
            below for composite parents.
      - [x] **U3.4** — Live Watch streams + ops drawer. fetch +
            ReadableStream bridge over grpc-gateway's ndjson; ResourceList
            and Detail subscribe to ResourceService.Watch; collapsible
            bottom drawer subscribes to OperationService.WatchOperations
            with the last 200 ops, in-flight count, and per-op links.
            Reconnect-with-backoff on transient errors.
      - [x] **U3.5** — Git status indicator in the header (10s
            poll of RepoService.GetStatus) + Push-now button when remote
            is configured; Watch-driven catalogue counts (one stream
            per kind, ADDED/DELETED updates); Vitest harness with unit
            tests for stream parsing, router, and status-badge format.
            Playwright headless-Chrome e2e explicitly deferred (~200MB
            of browsers + non-trivial CI is wrong tradeoff for a
            homelab project).
- [x] **Phase U4** — CUE/manifest editor (Monaco-based, server-side
      validation, diff view, `DryRunApply` RPC, destructive gates as
      checkboxes).
      - [x] **U4.1** — `ResourceService.DryRunApply` RPC server-side +
            optional `providers.DryRunner` interface for composite
            providers (k3s `Cluster` wired up; reuses the existing
            change-plan + catastrophic-check chain).
      - [x] **U4.2** — Monaco editor wired into `/edit/...` route,
            lazy-loaded so list/detail bundles stay light. 350 ms
            debounce on edits → SchemaService.Validate → Monaco markers
            + diagnostics card. Detail pane gets an "Edit" button.
      - [x] **U4.3** — Apply panel inline in the edit pane: one
            debounce fires Validate + DryRunApply in parallel; preview
            shows diff + child verbs + summary; required gates render
            as labelled checkboxes; Apply submits with gate flags and
            tails the resulting op via the existing ops store.
      - [x] **U4.4** — Monaco diff view. Tab toggle in the edit pane
            ("Editor" / "Diff vs applied"); read-only; shares the
            lazy Monaco bundle. Closes Phase U4.
- [x] **Phase U5** — Typed form editor (CUE-AST → form-schema bridge,
      AWS-console stepped sections, live manifest preview, view
      toggle).
      - [x] **U5.1** — `internal/schema/form` walks CUE → typed Field
            tree; `SchemaService.GetFormSchema` RPC ships it as
            JSON-in-string. Handles primitives, objects, arrays,
            optional+required, defaults, number bounds, const literals.
      - [x] **U5.2** — Svelte form renderer (`FormField.svelte`,
            recursive); three-way view toggle (Form / Editor / Diff);
            live YAML preview alongside the form; form edits drive
            the same `text` state as the editor so Validate +
            DryRunApply preview + Apply keep working unchanged.
      - [x] **U5.3** — Advanced field types: string-literal disjunctions
            → enums (rendered as select), regex constraints → pattern
            (rendered with HTML pattern attr + invalid styling), maps
            (`{[string]: T}`) → FieldMap (rendered as key/value
            add-row editor). Non-literal disjunctions still emit
            `unsupported`; stepped sections deferred until a real
            schema demands them.
      - [x] **U5.4** — `extraKeys` walks the form schema vs the parsed
            YAML to find non-roundtrippable paths; Form tab disabled
            with offending-keys tooltip when the editor carries
            anything the form would drop. View auto-snaps to Editor
            when an unknown key appears while on Form. Closes Phase U5.
- [x] **Phase U6** — Composite resource UX. Detail.svelte fans out one
      Get per child to render per-row status + drift pills; an
      aggregated "N children · M drifted · K unhealthy" pill rides next
      to the parent state in the header. Edit.svelte detects ownerRefs
      and blocks Apply with a banner pointing to the owner ("Edit X
      instead →"). Apply preview's child verbs link to each child's
      detail page (except for `create` verbs whose target doesn't exist
      yet). DAG view broken out as its own phase (Phase U9) now
      that arch Phase 8 has landed the plumbing.
- [x] **Phase U7** — Op orchestration polish. CancelOperation RPC +
      new StatusCancelled status (pending-only first pass; running ops
      still need cooperative cancellation in providers, parked).
      ListOperationsRequest gains source + since/until filters;
      GetOperation now returns manifest_json so the UI's retry button
      can pre-fill the editor with the exact failed payload (via
      sessionStorage handoff between the ops drawer and Edit.svelte).
      Ops drawer rewritten: status/source/text filter controls,
      per-row Cancel button on pending ops, Retry on
      failed/interrupted/cancelled, expandable parent rows with a
      substep checklist driven by include_children on
      WatchOperations.

### Phase U8 — Post-U7 polish (in flight)

Not a pre-planned phase; the punch list that emerged from actually
using the UI to author resources. Focus: turn "the editor works" into
"authoring a VM/Cluster is genuinely pleasant."

Shipped this session:

- [x] **U8.1** — ProxmoxNode as a first-class observed-only kind
      (`e7b8605` filter + `2f59e2c` node kind). Providers can now
      declare `ObservedOnlyKinds` so infrastructure discovered from the
      provider API (never applied) shows up in Get/List/Watch alongside
      user-managed resources.
- [x] **U8.2** — Managed-only filter on Get/List/Watch. Resources not
      in `applied_manifests` (unless observed-only or owned by an
      applied parent) are hidden from the API surface, matching the
      "openctl ignores out-of-band resources" direction.
- [x] **U8.3** — Periodic drift reconciler (`35820d3`). Background loop
      re-checks every managed resource on a configurable interval,
      logging drift transitions. Manual "Reconcile" button on the
      Detail page re-applies the stored manifest on demand.
- [x] **U8.4** — VirtualMachine schema expansion (`cb61619`). Docs,
      defaults, enums (osType/bios/machine/network model), bounded
      numbers (vlan 1..4094), and new fields wired through Go:
      `networks[].vlan/firewall/macAddress`, `cloudInit.searchDomain/
      nameservers`.
- [x] **U8.5** — Per-disk Proxmox flag knobs (`527c13b`). Schema +
      Go wiring for `disks[].ssd/discard/iothread/backup/cache` via
      new `SetDiskOptions` client helper that merges flags into the
      existing disk config string.
- [x] **U8.6** — k3s Cluster schema expansion (`2cc8a18`). Same
      docs/defaults/enums treatment. Introduces `#NodeSize` so size
      overrides render as structured number inputs instead of
      FieldAny freeform boxes.
- [x] **U8.7** — Create flow (`86bf57e`). New `/new` route reuses
      Edit.svelte in create mode; schema-driven seeded manifest;
      "+ New &lt;Kind&gt;" button on ResourceList.
- [x] **U8.8** — Create polish (`4db4927`). Optional composite fields
      collapse to `+ &lt;name&gt;` buttons until clicked; inline name-
      collision check against existing resource list.
- [x] **U8.9** — Form layout fix (`c64a09a`). Vertical row layout
      (label above input) so deep nested paths aren't crushed by the
      10rem-label-per-level grid; form pane widened to 2fr/1fr vs the
      manifest preview.
- [x] **U8.10** — Fix optional-composite expand (`5da3e02`). Empty
      `{}` and `[]` no longer count as "unset" for collapse purposes —
      previously fields with no required children (cloudInit,
      sshKeys, etc.) were stuck permanently collapsed.

Punch list (unstarted, prioritized):

- [x] **U8.11** — Provider-populated dropdowns (first slice).
      CUE `@options(kind="X" [, apiVersion="Y"])` attribute; form
      walker emits Field.OptionsSource; new `ui/src/lib/options.ts`
      lazy-caches resource-name lists keyed by (apiVersion, kind);
      FormField renders a select when a resolved options list is
      available. Wired for `VirtualMachine.spec.node` →
      ProxmoxNode. Storage / bridge / dependent dropdowns (e.g.
      storages on the selected node) still pending — needs a
      field-to-field dependency convention that this MVP doesn't
      model.
- [x] **U8.12** — Runtime actions on resources (VM lifecycle first
      slice). New optional `providers.Actioner` interface: providers
      declare per-kind action lists and handle DoAction. Two new
      RPCs on ResourceService: `ListActions` (used by Detail to
      build the button bar) + `InvokeAction`. Proxmox VM supports
      start / shutdown / stop / reboot; destructive actions (stop /
      shutdown / reboot) prompt for confirmation. Detail auto-
      refetches 800ms after invocation so status catches up
      before Watch does. Cluster kubeconfig download + VM console
      access still parked — different modality (file / websocket)
      than the fire-and-forget action RPC covers.
- [x] **U8.13** — Discriminated-union picker for VM image source.
      CUE convention `@oneOf(group="X")` — sibling fields sharing a
      group name render as a single picker in the form editor:
      radio-style buttons at the top, only the chosen alternative's
      sub-form appears below, switching alternatives clears the
      previous one. Wired for VirtualMachine.spec.{template,
      cloudImage, image}.
- [x] **U8.14** — Direct delete from Detail with a type-the-name
      confirmation (kubectl / AWS-console style). Success navigates
      to the list; the resource disappears on the next Watch tick.
      Not surfaced on List rows yet — Detail is the primary
      delete-from-UI path.
- [x] **U8.15** — Per-field validation error highlighting. New
      `schema.ValidateStructured` returns path-attributed errors
      via cueerrors.Errors; `DryRunApplyResponse.field_errors`
      ships them to the UI; Edit.svelte publishes a per-path map
      on a Svelte context; FormField adds a red left-border rail
      and inline message to the offending row. Bottom-panel error
      list stays as a fallback for path-less errors.
- [x] **U8.16** — List sort/filter/search. Free-text filter box +
      click-to-sort column headers (name / state / drift). Applied
      client-side over the live Watch snapshot so the stream keeps
      populating.
- [x] **U8.17** — Live progress on the detail page. Subscribes to
      the shared ops store and shows an inline banner for any
      pending/running op matching this resource; on terminal
      transition (op moves out of pending/running) auto-refetches
      so the observed state catches up promptly.
- [x] **U8.18** — Better create defaults. The seed manifest now
      pre-fills `metadata.name` with a kind-derived suggestion
      (`vm-a3b2`, `cluster-x9k1`, etc). Users can accept or type
      over. The suggestion is stable per-Edit-instance so the
      schema-upgrade path can still equality-check the stub.
- [x] **U8.19** — Copy/download YAML on detail. Two small buttons
      in the Desired manifest card head: Copy YAML (clipboard) and
      Download (as `<kind>-<name>.yaml`). Falls back to the observed
      resource for observed-only kinds that have no applied
      manifest.
- [x] **U8.20** — Manifest-preview toggle in the form view. Hide
      button in the preview head collapses the preview pane; a
      "Show manifest" affordance replaces it. Preference persists
      via localStorage.
- [x] **U8.21** — Map-of-objects rendering polish. When the map's
      value type is composite (object/array/map), the row switches
      to a stacked layout: key + remove on top; the nested sub-form
      spans the full width underneath, indented with a subtle
      left-border rail. Fixes the awkward alignment on things like
      `cloudInit.ipConfig`.

### Phase U9 — Composite DAG visualization (shipped)

Now that arch Phase 8 has landed the plumbing (Plan output, child
owner labels, per-child ops rows via the dispatcher refactor),
Detail for composite resources renders a real graph instead of just
the flat children list.

- [x] **U9.1** — Server-side DAG endpoint. `GetChildrenGraph` on
      `ResourceService` (`/v1/resources:childrenGraph`) synthesizes a
      `{nodes, edges}` graph. Structural source is the provider's
      `Planner` output (k3s Cluster → VMs + K3sNodes + AgentInstalls,
      each carrying `$ref` pointers), falling back to
      `registry.ChildrenOf` for non-Planner composites. Edges: `owns`
      (root → child) + `ref` (child → sibling), the latter parsed via
      the new `refs.Collect` walker so the UI never re-implements ref
      parsing. Node status is a coarse pill (`applied` / `pending` /
      `observed` / `missing`) derived from a live provider `Get`;
      planned children are always `managed`, observed-only children
      come back `managed=false`.
- [x] **U9.2** — Svelte graph renderer (`DagView.svelte`). Hand-rolled
      longest-path layered SVG layout (no new dep — graphs are tiny
      and the strict CSP disfavors CDN libs). Node = kind + name +
      status pill; `owns` edges dashed-gray, `ref` edges accent-blue
      with the source field on hover. Click a node to open its Detail.
- [x] **U9.3** — Live operation overlay. `DagView` joins graph nodes
      against the live operations store by `apiVersion/kind/name`,
      flattens parent + child op rows, and shows the latest
      pending/running/failed/interrupted/canceled op as a compact node
      pill. Clicking a graph node now opens the ops drawer focused on
      that resource, auto-expanding parent rows when the matching op is
      a child step. Operation status tone mapping is centralized in
      `format.ts`, including the backend's `canceled` spelling.
- [x] **U9.4** — Observed-only / unmanaged children (no applied
      manifest, not Planner-authored) render dim with a "read-only"
      badge and no `ref` edges, since no `$ref` metadata exists.

### Phase U10 — UI exposure gaps (backend features not reachable from the UI)

Punch list from a backend-RPC-vs-UI-usage audit (2026-07-07). The UI
covers nearly every RPC, so these are *capability*- and *feature*-level
gaps — shipped backend behavior a browser user can't reach — not missing
screens. Ordered by impact.

- [x] **U10.1 — Parameterized actions.** `ResourceService.InvokeAction`
      already carries a `parameters` map, but `ListActions` returned bare
      action-name strings with no parameter schema, so the Detail action
      bar could only fire zero-arg actions — leaving the **shipped k3s
      Cluster rolling upgrade** (`upgrade version=…`) unreachable from the
      UI. Fixed: `ListActionsResponse` now carries `action_specs`
      (`ActionSpec` + `ActionParameterSpec` — name/type/required/
      description/default) via a new optional `providers.ActionDescriber`
      interface (providers implementing only `Actioner` get name-only
      specs synthesized, so proxmox etc. are unchanged). The k3s provider
      declares `upgrade`'s required `version` param; the Detail action bar
      renders an inline input form for parameterized actions and passes the
      values through `invokeAction`. Backward-compatible (the `actions`
      name list is still populated).
- [x] **U10.2 — Node ops in the UI.** The k3s per-node `logs` and
      `restart` operations (previously CLI-only) are now Cluster-level
      **parameterized actions** on the in-process k3s provider, reusing the
      rolling-upgrade machinery: `enumerateUpgradeNodes` + the cluster cert
      bundle + `agentNodeUpgrader` (extended with `Logs`/`Restart`) drive a
      node's openctl-k3s-agent over mTLS. `logs` (params: `node` optional,
      `lines` optional) returns the journal as a download; `restart` (param:
      `node` required) restarts k3s. They surface automatically in the
      Cluster Detail action bar via U10.1's `action_specs` param form — the
      only UI change was nicer button labels + a destructive-confirm on
      restart. (`upgrade` was already reachable from U10.1.)
- [x] **U10.3 — Historical / filtered operation browsing.** The ops
      drawer's live store is capped at the most recent 200, so its
      status/source filters only reached that tail. Added a **"Load older"**
      control that queries `OperationService.ListOperations` (status/source
      pushed server-side) and merges the results into the drawer (deduped by
      id, live row preferred, newest-first), so operations beyond the live
      window are browsable. `ListOperations` was previously wired in
      `api.ts` but never called.
- [x] **U10.4 — RBAC visibility & gating.** The shell now shows the
      caller's role as a badge (amber for a read-only `viewer`), reading
      `WhoAmIResponse.role` (the server already populated it; only the TS
      type was missing the field). A `canMutate` derived store (`viewer` →
      false; every other role and the unknown/`--no-auth` case → true, since
      the server is the real gate) drives gating: Detail hides Edit/Delete
      and disables actions/Reconcile, Edit disables Apply, ResourceList
      hides "+ New" — each with a "read-only session" tooltip. *Deferred:* a
      user-management UI (no `UserService` RPC exists yet; `users.yaml` is
      hand-edited).
- [x] **U10.5 — `repo:pull` button.** The git-status header now has a
      **Pull** button (shown whenever a remote is configured, highlighted
      amber when the local is behind) alongside Push, calling the
      previously-unused `RepoService.Pull` wrapper — how an operator picks
      up out-of-band commits (another controller, a manual push to the
      remote).
- [x] **U10.6 — Advanced/composite-child kinds in the create picker.**
      `K3sNode` and `AgentInstall` (composite children a k3s `Cluster` fans
      out into) now carry an "adv" chip in the nav, and their create form
      shows an info banner explaining they're normally produced by a
      `Cluster` (AgentInstall in particular requires an existing Cluster's
      CA bundle) with a "Create a Cluster instead →" link.
  - [x] **U10.6a — Advanced flag is now backend-derived (was a hardcoded UI
        map).** The old `ADVANCED_KINDS` map in `catalogue.ts` is gone.
        `SchemaInfo` gained `advanced` / `owner_kind` / `advanced_note`, stamped
        by `SchemaService.ListSchemas` from a new optional provider capability
        `providers.AdvancedKindDescriber` (a provider declares which of its OWN
        kinds are composite-children + owner + note). The k3s provider declares
        `K3sNode` + `AgentInstall` → `Cluster`; `VirtualMachine` stays unflagged
        because it's proxmox's first-class kind, not a k3s child. External
        plugins carry it too: `pluginproto.KindInfo` gained `ownerKind` /
        `advancedNote`, forwarded by the external adapter's `AdvancedKinds()`.
        The UI (`Nav.svelte` chip, `Edit.svelte` banner) reads the flag off the
        catalogue entry and derives the "Create a &lt;owner&gt; instead" link
        from the child's own apiVersion, so any plugin composite is flagged with
        no client-side list.
  - [x] **U10.6b — Reference example for a plugin composite-child.**
        `plugins/example` gained a `Notebook` composite (a Planner that expands
        into one `Note` child per page, with owner labels) and declares `Note`
        as an advanced composite-child of `Notebook` via the handshake
        (`OwnerKind` / `AdvancedNote`). The external e2e test asserts the
        declaration survives the real subprocess wire round-trip into
        `AdvancedKindDescriber`. `docs/plugin-protocol.md` documents the field.
- [x] **U10.7 — Small polish.** Raw CUE viewer — a "Schema" toggle on each
      kind's ResourceList lazy-fetches `SchemaService.GetSchema` (previously
      never called). Kubeconfig download verified through the existing
      download-action path. **Dependent/cascading form dropdowns** shipped:
      the `@options` CUE convention gained `field` (a dotted path into the
      target resource, e.g. `status.storages`) + `dependsOn` (the sibling
      field whose value selects the instance, e.g. `spec.node`); the proxmox
      client lists a node's storages/bridges and a single-node `Get` enriches
      `ProxmoxNode.status.{storages,bridges}`; the form resolves a VM's disk
      `storage` / network `bridge` from the selected node (free-text fallback
      until a node is picked). *Deferred:* VM console (websocket modality —
      its own feature, different modality).

---

## Future goals (parked)

Cross-cutting items that don't belong to a single track. Promote into a
phase plan when ready to commit.

- [~] **Variables & secrets** — [docs/vars-secrets-design.md](docs/vars-secrets-design.md).
      **(A) secrets — Tier 1 SHIPPED.** A `$secret` spec-level marker
      (`base.#Secret` CUE helper) resolved at apply-time and **redacted from
      everything persisted** — the operations store, `applied_manifests`, the
      on-disk mirror, and git all keep the marker; only `provider.Apply` sees
      the value. Sources are a pluggable `SecretProvider` registry
      (`internal/controller/secrets`): v1 registers built-in `file`
      (`<state-dir>/secrets/<name>`, 0600) and `env`. The security-critical
      ordering: secrets resolve *after* the cache check + `refs_hash`, so a
      low-entropy secret's plaintext never enters a hashed/persisted column.
      VM `cloudInit.password` is annotated `@secret`; the form renders a
      secret-reference control (source + key) instead of a plaintext box.
      Bare plaintext still validates (back-compat). **Tier 2 — Vault
      SHIPPED.** A `secrets.providers` config block registers configured
      backends; a `vault` type resolves `{$secret: {provider: "vault",
      key: "secret/data/db#password"}}` over Vault's KV HTTP API
      (`internal/controller/secrets/vault.go` — dependency-free net/http, KV
      v1 + v2, `X-Vault-Token`/namespace, token via `tokenSecretFile`).
      Registration is pure (same resolver + redaction, no wire-shape change),
      proving the extensibility thesis. *Remaining:* other Tier 2 backends
      (cloud secret managers) + **Tier 3** external secret-provider plugins
      over `pluginproto` — same registration seam.
      **(B) parameterization — SHIPPED.** `openctl ctl apply -f vm.cue
      --values prod.cue` unifies the manifest with one or more CUE values
      files (repeatable flag), the `-var-file` analog:
      **(B) parameterization — SHIPPED.** `openctl ctl apply -f vm.cue
      --values prod.cue` unifies the manifest with one or more CUE values
      files (repeatable flag), the `-var-file` analog:
      `manifest.LoadCUEWithValues` builds each file as a `cue.Value` and
      unifies — a concrete value fills an abstract manifest field, overrides
      a default, and a conflict fails loudly (not last-writer-wins); an
      unfilled abstract field fails the concreteness check. YAML manifests
      are unchanged (`--values` on a YAML manifest is a usage error). Example:
      `examples/vm-parameterized.cue` + `examples/vm-values.cue`.
- [x] **Templates (MVP)** — parameterized starters. Go-defined
      templates compiled in (deferred a CUE-templating engine for
      user-authored templates as a future extension). New
      `TemplateService` with ListTemplates / GetTemplate /
      RenderTemplate RPCs. UI sidebar "Templates" link → picker
      grid → wizard form with live rendered-manifest preview +
      DryRunApply, submits through the normal Apply pipeline and
      navigates to the new resource's detail page.
      Two starters shipped: `ubuntu-server-vm` (Ubuntu 22.04 on
      Proxmox with cloud-init, QEMU agent, cloud image URL baked
      in) and `small-k3s-cluster` (k3s with static-IP networking).
      Each created resource is stamped with the
      `openctl.io/template: <name>` annotation for provenance.
- [x] **Two-way GitOps** — fsnotify watcher on the manifest mirror
      dir. On file change, parse + compare against applied_manifests
      + Apply if different (comparison guarantees loop-safety: our
      own DiskMirror writes trigger fsnotify events, but the content
      matches the store so we skip). File removals optionally submit
      Delete ops (opt-in via `deleteOnRemove: true`). Ops are tagged
      source="gitops" so the audit trail is honest. Opt-in via
      `manifests.gitops.enabled: true`. Debounces rapid successive
      writes (500ms) to handle editor truncate+write patterns.
- [~] **Multi-user auth** — OIDC integration, named sessions, RBAC on
      `ResourceService`. Cookie/session layer from U1 is the
      foundation.
      - *RBAC spine shipped:* the auth interceptors now resolve an
        `auth.Principal{UserID, Role}` (roles: viewer ⊂ editor ⊂ admin) and
        inject it into the request context; `ResourceService` mutations
        (Apply/Delete/InvokeAction) require editor+, reads (Get/List/DryRun/
        ListActions/GetChildrenGraph) require viewer+. The root token and all
        current sessions resolve to admin, so enforcement is a no-op in
        production until a non-admin identity source exists; `--no-auth`
        skips the interceptor entirely (every caller trusted).
      - *Identity source shipped — named API tokens:* `<state-dir>/users.yaml`
        defines named users with a role and a `tokenFile`; the auth interceptor
        resolves a user's bearer token to its `{UserID, role}` principal, so
        RBAC is now **live** for token/CLI callers (a viewer token is genuinely
        read-only). Chosen for lowest lock-in (no external IdP; OIDC can layer
        on later).
      - *Session role inheritance shipped:* the `sessions.role` column
        (migration 0010, defaulting admin) + `SessionService.Login` reads the
        caller's principal and mints the session with their user+role, so a
        viewer-token holder who logs in gets a viewer-scoped cookie.
        `--no-auth` still mints admin. Browser logins are now role-scoped.
      - *WhoAmI surfaces role:* `WhoAmIResponse.role` now reports the caller's
        RBAC level (session → its role, named-user/root → the principal's), and
        `openctl whoami` prints your user + role from the CLI. UI display is a
        small frontend follow-up.
      - *OIDC — SHIPPED (backend):* external IdP → claims → role, the last big
        auth slice. Design: [docs/oidc-design.md](docs/oidc-design.md). OIDC is
        a new session-minting front door (Authorization Code + PKCE, discovery,
        claims→role **deny-by-default**) that reuses the shipped session/cookie/
        RBAC machinery — it only adds an identity source. Config
        `auth.oidc` block (`clientSecretFile`, `roleClaim`+`roleMapping`,
        `defaultRole`); `internal/controller/auth/oidc.go` (go-oidc discovery +
        JWKS verify + highest-role mapping) + `internal/controller/server/
        oidc_http.go` (`/auth/oidc/login` + `/auth/oidc/callback`, state+PKCE
        cookies, mints a session and sets the `openctl_session` cookie).
        Coexists with root token + named tokens (`--no-auth` unchanged). Tested
        against a **fake IdP** (`oidc_test.go` — real go-oidc verify: happy
        path, highest-role-wins, deny-by-default, wrong-audience + expired
        rejection). **UI "Log in with SSO" button SHIPPED:** the login page
        probes an unauthenticated `/auth/oidc/enabled` (only mounted when OIDC
        is configured) and, when present, renders a "Log in with SSO" button
        linking to `/auth/oidc/login`. *Remaining:* validation against a real
        IdP (the one step that needs an actual provider).
- [x] **Terraform / OpenTofu provider host** *(Tier 1 — see
      [docs/direction.md](docs/direction.md))* — consume the existing
      Terraform provider ecosystem (AWS, GCP, Azure, Cloudflare, …)
      instead of hand-writing every provider, by adding a *second
      implementer* of the openctl provider interface that delegates to
      any `terraform-provider-*` binary over tfplugin6 gRPC. One adapter
      → the whole registry (the breadth multiplier for the north-star
      demo). Full design — the layering, RPC mapping, the "wrap providers
      not the orchestrator" subtlety, and the three hard parts honestly
      assessed (schema overlays; the new `provider_state` opaque-blob
      store as openctl's fifth persistence store, distinct from
      `applied_manifests`; and unknown/"known after apply" support
      contained to `refs` + `DryRun`) — is in
      [docs/plugin-architecture.md](docs/plugin-architecture.md).
      Sequence: ship the native external plugin protocol first with the
      TF host as an explicit second consumer, so the interface is shaped
      right. Precedent: Crossplane Upjet, Pulumi TF Bridge, Flux
      tf-controller. Target OpenTofu for the license story.
- [x] **Cloudflare provider (native)** — `plugins/cloudflare`, a native
      pluginproto external provider (stdlib-only, hand-rolled REST v4
      client) managing `cloudflare.openctl.io/v1` **DNSRecord** and
      **Tunnel**. Stateful via `CapabilityState`: Cloudflare-assigned
      record/tunnel IDs round-trip through the `provider_state` store, so
      openctl owns create→update→delete by ID (out-of-band deletes are
      recreated on apply). The tunnel **run token is a `get-token` action**,
      not status — it never lands in the git-synced state mirror (mirrors
      the k3s kubeconfig-as-action precedent). Ships CUE schemas (validated
      through the real external-schema path in tests) + full fake-API unit
      lifecycle tests + a subprocess handshake e2e. Chosen over wrapping the
      Terraform Cloudflare provider through `tfhost` (at the time tfhost
      couldn't yet host a real framework provider — see the tfhost hardening
      item below, which has since closed that gap); the native plugin ships
      working Cloudflare today and validates the "wide, infra-only" thesis.
      *Next:* validate against a real Cloudflare account; consider Zone
      (observed) and WAF/ruleset kinds.
- [x] **tfhost hardening — real providers (protocol 5 + 6, msgpack, nested
      blocks).** The four gaps that blocked hosting real `terraform-provider-*`
      binaries are closed. **msgpack state decoding** + **nested-block/typed
      config encoding** now go through the *public* `tfprotov6` value codec
      (`NewDynamicValue` / `DynamicValue.Unmarshal`) against a schema-derived
      `tftypes` type (values.go) — no deprecated API, full fidelity (the old
      slice sent JSON and couldn't decode msgpack or encode nested blocks).
      **Protocol 5** is negotiated alongside 6 via go-plugin `VersionedPlugins`;
      a protocol-5 (SDKv2) provider is driven through `v5adapter` (client_v5.go)
      converting the field-identical v5⇄v6 messages, so the adapter stays on
      tfplugin6 types (stubs vendored in `pkg/tfplugin5`). **Real-binary e2e:**
      `plugins/tf-fake` upgraded to a nested-block, msgpack-emitting framework
      provider (protocol 6), plus a gated test driving the *published*
      `hashicorp/time` provider (protocol 5) end-to-end —
      create→read→delete `time_static`, decoding its computed msgpack outputs.
      This makes tfhost able to host real SDKv2 and framework providers
      (incl. the Terraform Cloudflare provider). *Next:* UpgradeResourceState
      wiring; real-provider validation in CI (currently gated/local).
- [ ] **Workload deployment + unified cross-layer graph** *(design:
      [docs/deployment-model.md](docs/deployment-model.md))* — grow openctl from
      an infra control plane into a *unified* one that also manages/sees Layer 1
      workloads. A **purpose-built** `plugins/k8s` provider (Helm Go SDK +
      client-go — the Helm SDK is the per-release reconcile engine, so it's not
      "reimplement Argo") deploys `HelmRelease`/`Manifest` to any cluster
      (openctl `Cluster` by `$ref`, or an external kubeconfig); charts from HTTP
      + OCI; values via `$secret`. **Argo** is bootstrapped + read/aggregated
      (create-optional) for pure apps. An **opt-in `Platform` composite**
      (nothing on by default) natively runs the infra-coupled layer —
      **Traefik** ingress + **cloudflared** (token wired from the `Tunnel`) —
      drawing the native/GitOps seam at *infra coupling*. Payoff: the UI graph
      extends up into workloads and down to metal + edge (pod → cluster → VM →
      host; workload → Tunnel → DNSRecord) — the slice a cluster-scoped tool
      like ArgoCD structurally can't show. Phased 1–6.
  - [x] **Phase 1 — `plugins/k8s` + `HelmRelease` (the engine).** Native
        pluginproto plugin driving the Helm Go SDK (`helm upgrade --install` /
        get / list / uninstall) against an explicit kubeconfig; **HTTP + OCI**
        charts; `$secret` values; wait-for-ready. Nearly stateless (Helm keeps
        release state in-cluster). Tested hermetically (Helm memory driver +
        fake kube client + a local chart) and **e2e against a live k3d
        cluster** (published podinfo from HTTP *and* OCI: apply→get→upgrade→
        delete→NotFound, gated on `KUBECONFIG_E2E`).
  - [x] **Phase 2 — cross-layer credential resolution.** A `HelmRelease`
        targets an openctl-managed cluster by resolving its kubeconfig from the
        k3s Cluster's `status.outputs.kubeconfigPath` via openctl's existing
        `$ref` marker (no new controller machinery — `$ref` already resolves a
        nested status field of another resource before the provider runs, and
        DAG-orders the release after the cluster). The plugin reads the resolved
        path and stores only the **path** (not the kubeconfig bytes) for
        Get/Delete — improving on Phase 1's stored-content posture. Inline
        `spec.kubeconfig` (external clusters) still supported. Verified: plugin
        unit (path read + re-read), **e2e vs k3d** via the `kubeconfigPath`
        route, and a root-module refs test resolving a HelmRelease's `$ref` →
        Cluster nested `status.outputs.kubeconfigPath`. (Also corrected the
        design doc: the real marker is `$ref`, not the `valueFrom`/`spec.cluster`
        shorthand.)
  - [x] **Phase 3 — `Manifest` kind (server-side apply).** Applies raw
        Kubernetes YAML (multi-doc) via a client-go dynamic client + discovery
        RESTMapper, server-side-apply with field manager `openctl-k8s`. Tracks
        applied objects in state (GVR+ns+name) so it **prunes** objects that
        leave the manifest on a later apply and cleans up on delete; Get reports
        how many tracked objects are live (Ready/Degraded). Credential fields
        mirror HelmRelease (`kubeconfigPath` `$ref` or inline `kubeconfig`),
        factored into a shared `kubeconfigState`. Verified: unit (multi-doc
        parse, prune diff) + **e2e vs k3d** (SSA two ConfigMaps → get → prune one
        (confirmed deleted) → delete). This is the escape hatch for non-Helm glue
        (Namespaces, ConfigMaps) and, later, Argo `Application` CRs.
  - [x] **Phase 4 — opt-in `Platform` composite.** A curated, infra-coupled
        platform layer that fans out into one Helm release per **enabled**
        component (nothing on by default): **Traefik** ingress + **cloudflared**.
        Since an external plugin's `Plan` children aren't auto-applied by the
        controller (`ChildDispatcherFrom` is k3s-only), `Apply` installs the
        component releases directly (reusing the Helm engine); the provider
        advertises `CapabilityPlan` so the UI graph shows the fan-out (children
        with owner labels). Disabling a component uninstalls it (prune); Get
        aggregates component health (Ready/Degraded). The cloudflared run token
        flows as a `$secret` in that component's values — resolved before Apply
        so Helm gets the real token, but only the raw marker persists (no leak);
        it's user-provided since openctl has no action-output→secret bridge yet.
        Verified: unit (fan-out, owner labels, prune diff) + **e2e vs k3d**
        (enable Traefik → real release installed → disable → pruned
        (confirmed gone) → delete).
  - [x] **Phase 5 — Argo bootstrap + aggregation.** Bootstrap: `argocd` is now a
        `Platform` component (argo-cd chart). Aggregation: a read-only
        `ArgoApplications` kind (cluster ref + optional namespace, default
        `argocd`) whose Apply/Get read the live Argo `Application` CRs via the
        dynamic client and summarize each app's name + health + sync into status
        (Ready/Degraded); Delete is a no-op. This sidesteps the global-`List`
        problem — aggregation is a named per-cluster resource. Creating
        Applications declaratively is already covered by the `Manifest` kind, so
        this stays read-only (create-optional, read-baseline as designed).
        Verified: unit (summarize, observed phases, argocd component) + **e2e vs
        k3d** (register the Application CRD + a sample Application with
        health/sync → read it back through the provider).
  - [x] **Phase 6 — unified cross-layer graph.** The UI graph renderer
        (`DagView.svelte`) is fully kind-agnostic, so the work was entirely
        backend: `GetChildrenGraph` now (a) collects `$ref` edges from the
        **root's own spec** (previously only child specs) and (b) walks the
        composition + `$ref` graph **breadth-first with a visited set + depth
        cap** (previously depth-1). So querying a `HelmRelease` spans
        HelmRelease → (kubeconfigPath `$ref`) → Cluster → (Plan) → K3sNodes/VMs
        in one graph — the cross-layer view a cluster-scoped tool (ArgoCD)
        structurally can't show — and the existing UI renders it with **zero
        frontend changes**. Verified: unit (multi-level span with root-`$ref` +
        recursion into the Cluster's Planner; existing depth-1 tests still pass).
        **Deployment model Phases 1–6 all shipped.**
  - [x] **Cross-layer graph follow-ons — both shipped.**
    - **VM→host placement edge** (#129). A k3s `VirtualMachine` pins itself to a
      host via a plain `spec.node` string; `GetChildrenGraph` now synthesizes a
      `VM → ProxmoxNode` edge from it, completing the workload → Cluster →
      K3sNode → VM → **host** spine. Graph-only, not a `$ref` (a `$ref` would
      couple VM Apply to the observed-only ProxmoxNode being fetchable); the
      host is a terminal node so it doesn't drag in every other guest on the box.
    - **Upward-into-workloads** (`ChildrenOf` on `plugins/k8s`). A `HelmRelease`
      / `Manifest` now hangs its in-cluster objects (Deployments/Services/…)
      under it in the graph. Required one backward-compatible protocol change:
      `pluginproto.RefParams` gained a `State` field so the external adapter can
      thread a stateful plugin's kubeconfig into the children query; HelmRelease
      enumerates via the in-cluster release manifest (`helm get manifest`),
      Manifest from its persisted object refs. Verified: unit (manifest→refs
      mapping, adapter state-threading) + e2e-vs-k3d (podinfo → real
      Deployment/Service). Pods-per-Deployment (needs a live owner-ref walk) is
      a possible future; the release's declared objects are the honest baseline.
- [x] **Provider credential editing** — new ConfigService RPCs
      (ListProviders / UpsertProvider / DeleteProvider) that read/
      write ~/.openctl/config.yaml. UI Providers page with add /
      edit / delete forms. Scope covers the common one-context/one-
      credential-per-provider case; secrets never leave the server
      (has_secret bool + edit-with-blank-preserves semantics).
      Multi-context configs still editable by hand.
- [x] **Cancel of `running` ops** — the dispatcher wraps each op in a
      per-op cancelable context and registers a cancel func; CancelOperation
      aborts a running op's context (CancelRunning), which the op completes
      as `canceled` (Store.Complete now accepts the canceled terminal
      status; the completion write is detached from the canceled context so
      it still lands). Cancellation is cooperative — the op stops once its
      provider yields (proxmox threads ctx through its HTTP client; k3s
      checks ctx between install steps). The ops drawer's Cancel button now
      shows on running rows too.
- [ ] **Client-side CUE WASM validation** — faster editor diagnostics
      without a server roundtrip.
- [x] **Historical diff** — RepoService.GetResourceHistory +
      GetResourceAtCommit; Detail.svelte History card with a commit picker
      diffing a revision against the current desired manifest.
- [x] **UI for controller config** — new ConfigService
      GetControllerConfig / UpdateControllerConfig RPCs
      (`/v1/config/controller`) read/write the controller-behavior
      blocks of `config.yaml`: reconciler (enabled + interval) and a
      new `operations.retainPerResource` field (wired into
      `operations.New` via `resolveRetainPerResource`). UI "Settings"
      page (Providers-page-style form) with a persistent "restart
      required to apply" banner — every tunable is read once at
      startup, so there's no hot-reload. *Dispatcher concurrency* was
      intentionally NOT exposed: the dispatcher is a single-loop,
      one-op-per-resource design with no worker-count knob to tune.
      Follow-up if ever wanted: a config-watch/SIGHUP reload path so
      changes apply without a restart.
- [x] **Mobile-friendly layout** — app shell is now responsive: below 48rem
      the fixed 18rem sidebar collapses into a hamburger-toggled off-canvas
      drawer (backdrop + Esc to close; closes on navigation), the header
      wraps, and `main` goes full-width. Layout tokens (`--sidebar-width`,
      `--bp-mobile`) added to app.css. The side-by-side editor/preview panes
      (Edit form-view + TemplateWizard) now stack into a single column below
      48rem (preview un-stickied). The content tables (ResourceList, Providers,
      Detail) are wrapped in a `.table-scroll` container (app.css) so wide
      tables scroll within their region instead of the page; OpsDrawer is left
      as-is (its own vertical-scroll + sticky-header + ellipsized cells already
      contain it). The mobile-friendly layout is now functionally complete.
- [x] **Plugin-defined CLI subcommands** — generic protocol + CLI
      registration landed, and the k3s plugin ships `logs`/`restart`/`upgrade`
      handlers backed by the per-node agent client (`upgrade` is a
      sha256-verified binary swap).
      See DESIGN.md "Plugin-defined CLI subcommands."
- [x] **Default-timeout problem** — verified. The controller's
      submit-returns-immediately model means the global `--timeout` (300s,
      used for the fast gRPC submit + exec'd-plugin executors) is fine; the
      only mismatch was `ctl apply/delete`'s `--wait-timeout`, whose 5m
      default was shorter than a real cluster create (~10-15m) so the CLI
      reported "did not finish" while the op ran on fine server-side. Bumped
      the wait default to 30m (the op keeps running if it fires; poll with
      `openctl ctl op get`).

---

## Recently completed (housekeeping)

- fix: **control-plane integration cleanup** — recovery reports temporary-directory
  cleanup failures and preserves wrapped restore errors; SSH observation recognizes
  wrapped exit errors. Overview reads use fixed SQL predicates and avoid copying
  operation records. Import grouping and Go analysis findings are resolved.
- fix: **deadline and installation correctness** — operation waits distinguish
  local wait expiry from parent-context deadlines even when gRPC observes expiry
  before the context timer fires. Atomic binary installation applies the requested
  permissions despite restrictive umasks or leftover staging files.

When phases or followups land, move them up out of "pending" into their
detail doc's marked-complete section, then leave a one-line entry here
with the commit hash for at-a-glance history. Trim to the last 10.

- feat: **cross-op dependency scheduling** (#74, design #70) — hoists the
  composite-apply DAG up to the dispatcher, **flag-gated default-off**
  (`OPENCTL_CROSS_OP_SCHEDULING`). On opt-in, `drainScheduled` claims the whole
  pending batch and runs it through `operations.RunGraph`: independent ops
  concurrent (`OPENCTL_CROSS_OP_CONCURRENCY`, default 4), dependent ops ordered
  by `$ref` edges (`crossOpEdges`, the op-level analog of `RefChildEdges`).
  Failure isolated (a failed op doesn't stop independents); `$ref` cycle falls
  back to unordered so nothing is left claimed-but-unrun. Default path is
  unchanged FIFO. Remaining: flip the default after homelab validation (where
  the reopened locked decisions need sign-off).
- test/docs: **provider contract hardening** (#67–#69, #71–#73) — a reusable
  `providertest.Suite` conformance battery encodes the `providers.Provider`
  contract once (Apply identity, Get-after-Apply round-trip,
  `*providers.NotFoundError` on missing Get, idempotent Delete, Delete-removes,
  List), with `Capabilities` flags for legitimate variations (`SupportsList`,
  `NoOpOnExisting`) and self-tests proving it fails violators. Bound to all
  three provider classes: external-plugin adapter (#68), Terraform host (#68),
  and compiled-in proxmox VM (#72). Binding proxmox surfaced and fixed two
  contract gaps: `Apply` returned a nil `Resource` (#71, now reads observed
  state back) and `applyVM` mutated an existing VM instead of the CONTROLLER.md
  no-op (#73, now no-ops + surfaces drift). The `$ref`/DAG model (DESIGN.md,
  #67) and provider contract (docs/plugin-protocol.md, #69) are documented.
  Follow-up: k3s Cluster is composite, out of the atomic battery's scope.
- feat: **dependency-DAG apply ordering** — composite Apply now orders its
  children with a real dependency graph + topological sort instead of
  hand-coded kind phases. New generic scheduler `operations.RunGraph`
  (topo order, cycle detection, bounded concurrency) driven by
  `operations.RefChildEdges`, which derives edges from the children's `$ref`s
  (a K3sNode depends on its VM and — for joiners — the first control plane).
  Two non-`$ref` constraints are added as explicit barrier edges: the interim
  state stub (after all VMs) and the CA-bundle aggregation (after all
  K3sNodes, gating agents). `applyClusterViaPlan` reduces to building tasks;
  ordering falls out of the graph. Serial by default (preserves SSH-install
  semantics + the existing dispatch-order test); `OPENCTL_APPLY_CONCURRENCY=N`
  opts into parallel provisioning of independent nodes. Graph is generic and
  reusable by any composite provider. Adds cycle detection the phase loops
  lacked. Tests: topo/cycle/unknown-dep/dup/error-propagation/parallelism +
  k3s first-CP-before-joiners.
- feat: **k3s node placement across Proxmox _endpoints_** — a k3s `Cluster`
  can now spread its VMs across separate Proxmox endpoints, not just hosts
  within one. Mechanism (Proxmox provider): the controller loads every
  configured proxmox context and `pmprovider.NewMulti` holds a client per
  endpoint; a VM's `spec.context` selects its endpoint, and reads by name
  resolve the owning endpoint via an index/full-scan. Policy (k3s): pools gain
  `context` and a general `targets: [{context, node}]` list; `PlacementTargets`
  stamps `spec.context`+`spec.node` onto each VM child, which rides the
  ChildDispatcher to the provider unchanged (routing spine untouched).
  Spreading the control plane over per-endpoint targets keeps etcd quorum when
  a whole Proxmox server dies. Scoped to endpoints sharing one L2 (single
  bridge / IP range / mutual reachability); separate-L2 spread (per-endpoint
  subnets, routable join) is the documented follow-on. CUE schema + README +
  tests; single-endpoint configs behave exactly as before.
- feat: **k3s node placement across Proxmox hosts** — a k3s `Cluster` can
  now spread its VMs across multiple provider hosts instead of piling every
  node onto one. `spec.compute.nodes` sets a cluster-wide host pool and
  `spec.nodes.controlPlane.nodes` / `spec.nodes.workers[].nodes` override it
  per pool; VMs are assigned round-robin within each pool (three CP replicas
  over three hosts land one each, keeping etcd quorum across failure domains).
  `resources.PlacementHosts` threads the chosen host onto each VirtualMachine's
  `spec.node` in both the `Cluster.Apply` and `Plan`/dispatcher paths; empty
  lists leave `spec.node` unset for the provider default (fully backward
  compatible). Covers only different physical nodes within one Proxmox
  endpoint — spanning separate Proxmox *endpoints* still needs per-pool
  context selection. CUE schema + README + tests.
- feat: **`provider_state` opaque store** — migration 0009 +
  `internal/controller/providerstate` (per-resource state/private/schema_version
  blobs, keyed like applied_manifests). The external adapter now round-trips
  state for plugins advertising `CapabilityState` (load-before/save-after each
  Apply/Get/Delete), so stateful external providers are fully supported. This
  is the controller-side prerequisite the Terraform host (Tier 1 item 2)
  reuses. Stateless plugins are unaffected.
- feat: **TF host provider adapter lifecycle** — explicit Kind → Terraform
  resource type mappings now satisfy the openctl `providers.Provider` contract:
  Apply runs `PlanResourceChange` + `ApplyResourceChange`, Get runs
  `ReadResource`, and Delete applies a null planned state while persisting
  opaque `DynamicValue` + private blobs in `provider_state`. Tests exercise the
  path against the in-repo `tf6server` fake provider and SQLite state store.
- feat: **TF host schema-to-CUE translation** — mapped Terraform resource
  schemas now generate standalone external CUE schemas and register during
  TF-host provider construction. Generated schemas validate desired `spec`
  fields, omit computed-only provider outputs from desired input, and surface
  through the same registry/SchemaService path as plugin-supplied schemas.
- feat: **Proxmox bootstrap install plumbing** — `openctl-controller install
  --target proxmox://context?...` now has a tested target parser/defaulting
  contract, creates an openctl controller VM through the existing Proxmox
  provider, waits for a static or guest-agent-reported IP, then reuses the
  SSH Linux installer for the controller deployment. Homelab validation still
  gates marking the roadmap item complete.
- fix: **Proxmox bootstrap install hardening** — template-based VM clones now
  pass `disks[0].storage` through to the Proxmox clone `storage` parameter, so
  `disk-storage=` actually controls the target storage for self-hosting
  installs. `--ssh-key ~/...` is also expanded consistently for SSH installs
  and the Proxmox handoff path.
- (#42–#45) — feat: **external plugin protocol (Tier 1 item 1)**, shipped
  in four phases. #42 `pkg/pluginproto` (persistent-process, id-correlated
  JSON-over-stdio protocol + Client + Handler SDK). #43 external provider
  adapter + registry/config `command:` wiring (capability-gated optional
  interfaces; only Planner needs a wrapper). #44 plugin-supplied CUE
  schemas threaded through validation + SchemaService. #45 the
  `plugins/example` reference provider (file-backed Note), a real-subprocess
  e2e test, and `docs/plugin-protocol.md`. Opaque state/private blobs are
  carried on the wire now so the Terraform host (item 2) needs no protocol
  change; their persistence store lands with item 2.
- `aa7b2a0` (#17) — fix: harden the proxmox provider: thread
  `context.Context` through the whole client (cancelable HTTP; polling
  loops honor `ctx.Done()`) and stop collapsing every lookup error to
  NotFound (new `client.ErrNotFound` sentinel; `applyVM` no longer clones
  a duplicate on a transient blip). Tests cover the sentinel split,
  context cancellation, and the apply not-found/transient branches.
- `e2af31a` (#16) — feat: serve the gateway over HTTP/2 (TLS, reusing the
  controller's self-signed cert) so browsers multiplex ~100 streams over
  one connection, ending the HTTP/1.1 ~6-conns/origin starvation class.
- `0cb047b` (#15) — build: sign macOS binaries with a stable self-signed
  `openctl-dev` identity so per-app firewalls (LuLu / Little Snitch) stop
  re-blocking every `make build`. No-op off macOS.
- `df967ea` (#14) — fix: bound consecutive Watch list-error retries and
  release the stream on a sustained provider outage (so a dead Proxmox
  no longer pins a browser connection + gateway stream open forever);
  adds a 5s TCP dial timeout to the Proxmox client.
- `30a14ab` — fix: resource Watch streams now tolerate transient
  provider List failures (for example Proxmox route flaps), log the
  outage, preserve the previous snapshot, and retry on the next poll
  instead of surfacing a fatal UI HTTP 500.
- `195fca4` — test: operations cache tests no longer rely on flaky
  submit races under the CI race detector; coverage still exercises
  verifying-trace cache disabled and refs-hash cache-miss behavior
  (follow-up to `cefc7b0`).
- `218f44a` — fix: packaged k3s agent binaries into controller
  install and taught Cluster apply to resume from a persisted
  Provisioning stub after a controller rebuild/restart.
- `975aee9` — fix: nil-safe K3sNode client close after SSH-drop
  reconnect failures.
- `02add4c` — fix: K3sNode install tolerates SSH disconnects caused
  by k3s.service startup reconfiguring networking; reconnects and
  verifies service health + node-token before succeeding.
- `db0d4b3` — fix: k3s install waits for cloud-init and runs
  curl-piped shell with pipefail so curl failures cannot be hidden.
