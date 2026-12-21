---
name: license-offline-startup-verification
description: Use when a change touches uscreen's offline license startup path (internal/license EnsureValid, ensureValid, verifyCached, loadCachedActivation, the activation.json cache or its seeding from USCREEN_LICENSE_ACTIVATION, valid_until expiry, the license_key/device_id match, or the signed revocation list check CheckRevocations). Runs a bounded exhaustive check of the promise that a valid activation file starts the kiosk and an invalid one does not.
---

# Offline license startup verification

## The promise

With `Server == ""`, `EnsureValid(cfg)` succeeds exactly when at least one
activation source the kiosk can see at that restart is a valid license for the
configured machine: the envelope verifies under the configured public key,
`license_key` equals `cfg.LicenseKey`, `device_id` equals `cfg.DeviceID`,
`now <= valid_until`, and the signed local revocation list does not reject it.

The two sources are the cached `<StateDir>/activation.json` (written by an
earlier run) and the pre-placed file at `cfg.ActivationPath`
(`USCREEN_LICENSE_ACTIVATION`).

Harm: a kiosk that is refused a valid license stays dark after the operator
drops in a renewed activation file, and a kiosk that accepts an expired,
revoked or other-machine license keeps running without a license.

## Run it

From the repo root, one command:

```sh
bash .agents/skills/license-offline-startup-verification/run.sh
```

Warm run is about 1.5 s. The first run on another machine downloads the
Go 1.27.3 toolchain that `go.mod` pins (about 10 s) into this skill's
`.cache/`, which is gitignored. Requires `go` (any recent version) and Java is
not needed: this is a Go check, not a TLA+ model.

**Expected result today: exit 1**, from `TestFVOfflineStartupAvailability`
alone, with exactly 24 violating states (6 for each of the cached slots
`expired`, `bad-signature`, `wrong-license`, `wrong-device`). That is the
known finding F1 in [KNOWN-FINDINGS.md](KNOWN-FINDINGS.md). The soundness test
and the direct revocation test pass. Anything else is new.

## What the check is

`run.sh` runs `go test -run '^TestFV' ./internal/license` with
`-overlay overlay.json`. The overlay makes `fv_license_startup_test.go` (this
directory) appear as `internal/license/zz_fv_startup_overlay_test.go` for that
one build, so no file is added to the product package and the harness calls
the real unexported `verifyCached` / exported `EnsureValid` code. Both Go
caches live in `.cache/` here; the host's `GOPATH` is not touched.

The harness enumerates a bounded space of on-disk states and calls the real
`EnsureValid` once per state:

- **cached slot × activation-file slot**: 6 × 6 contents: absent, valid,
  expired, signed by another key, other license, other device;
- **revocation list** in `<StateDir>/revocations.json`: 9 contents: absent,
  hit, wildcard `*`, stale (before issue), other device, other license,
  `revoked_at == issued_at`, a mixed list that hits after earlier misses, a
  mixed list that never hits.

That is 324 states. `TestFVOfflineStartupSoundness` asserts accepted ⇒ valid
available; `TestFVOfflineStartupAvailability` asserts valid available ⇒
accepted. `TestFVCheckRevocationsDirect` pins the same revocation oracle on
the 9 list variants through `CheckRevocations` directly.

### Bounds

- Times are relative to one `time.Now()` captured at test start: a valid
  token has `issued_at = now−1h`, `valid_until = now+24h`; the expired token
  has `now−48h` / `now−1h`; revocation times are `now−30m` (hit), `now−2h`
  (stale) and `now−1h` (equal to `issued_at`).
- Fixed `license_key` `SEAT-FV-LICENSE`, fixed `device_id` `fv-device`, and two
  deterministic Ed25519 keys (seed bytes 0x11 and 0x22).
- Each state gets a fresh temp `StateDir` and `ActivationPath`, `Server` is
  empty, and `EnsureValid` is called once.
- This enumerates classes of inputs, not every byte string. It does not
  exercise `now == valid_until`, empty-string license fields, or arbitrary
  JSON.
- Signature correctness is Go's `crypto/ed25519`; the check only shows that
  an envelope signed by another key is rejected. It does not prove Ed25519.

### Not covered

- The online path: `refreshOnline`, `postActivation`, `fetchRevocations`
  (any non-empty `Server`).
- Signing side: `Sign`, `AppendRevocation`, `HasRevocation`,
  `GenerateSeed`, `KeypairFromSeed`.
- `cmd/license` CLI behavior, `main.go` `ensureLicense` env wiring,
  `internal/deviceid`, the frontend.
- A revocation envelope with a bad signature or an unsupported `Type`; file
  I/O errors; two concurrent `EnsureValid` calls; wall-clock changes.
- `Token.Status` and `Token.LicenseExp` (verifyCached never reads them; they
  are not part of the property). `cmd/license issue --expires` already caps
  `valid_until` at the license expiry.

## Coverage record

**Sync commit: `7a85418a77992ef33ee3864f31f039c8f2c80d77`** (HEAD when the
check was last run and confirmed to describe the code, 2026-12-20). The
covered files below equal HEAD; unrelated files were dirty in the working
tree and are not part of this check.

| File | Functions in the verified path | Blob at sync commit |
| --- | --- | --- |
| `internal/license/client.go` | `EnsureValid` (69-72), `ensureValid` (85-142), `verifyCached` (146-183), `loadCachedActivation` (185-194), `loadRevocations` (289-298), `readEnvelope` (300-308) | `9a723cc3a702e15820856d48afa7aec63f26ef65` |
| `internal/license/revocations.go` | `CheckRevocations` (58-80), `RevokedAheadOf` (41-43) | `bc95a1f95de3c63a240686237a8eabb0106f756a` |
| `internal/license/envelope.go` | `Verify` (49-62) | `478ef2994b3585aed2acee154d79d37c06ddde0d` |
| `internal/license/token.go` | `Token` JSON fields used by the checks (8-20) | `c45d31556c967524651751194b936484566bb5ad` |

Statement coverage of `internal/license` with only these tests:
`EnsureValid` 100%, `ensureValid` 55.9% (the rest is the online branch),
`verifyCached` 88.2%, `loadCachedActivation` 83.3%, `loadRevocations` 83.3%,
`readEnvelope` 100%, `Verify` 77.8%, `CheckRevocations` 85.7%,
`RevokedAheadOf` 100%; whole package 44.2% (online and signing code are 0%).

The oracle comes from `docs/seatkey-integration.md` §3.2 (startup order) and
§3.4 (revocation rule); its wording is `revoked_at > issued_at`, license
match, device match or `*`.

## Does my change touch the verified code?

An empty result means the covered files still equal the sync commit:

```sh
git diff --name-only 7a85418a77992ef33ee3864f31f039c8f2c80d77 -- internal/license docs/seatkey-integration.md
git status --short internal/license
```

Any path from the first command or any line from the second needs, at
minimum, a run of `run.sh`; if the change is intentional, follow "Updating
the verification" below. Changes elsewhere (`cmd/license`, `main.go`,
`src/`, `internal/deviceid`) are outside this property.

## Reading a result: real bug or modelling error?

- `TestFVOfflineStartupSoundness` failure: a state accepted an activation that
  is not valid. This is a serious new finding, not the known one. Check the
  scenario name in the output: it names `cache=`, `file=` and `revocations=`.
- `TestFVOfflineStartupAvailability` failing in the 24 states listed in
  KNOWN-FINDINGS.md is F1. A failure in any other state is new.
- `TestFVCheckRevocationsDirect` failure: the oracle says a matching entry
  whose `revoked_at` is strictly after the token's `issued_at`, with matching
  license and device (or `*`), must return `ErrRevoked`, and nothing else may.
- The harness calls the real `EnsureValid`, so the observed return is real
  behavior, not a model. The only thing that can be wrong is the **oracle**
  (`fvSlotValid`, `fvRevocationApplies`, `fvWant`). Before calling a failure a
  modelling error, re-read the property at the top and docs §3.2/§3.4. If
  they agree, it is a real bug; do not edit the oracle to make it pass.
- Reachability: states are laid on disk directly instead of replaying a
  previous run, but each one is exactly what a previous run writes:
  `ensureValid` stores `activation.json` at client.go:120-121 and the server
  path at :253, and `revocations.json` at :286. A scenario row can be
  reproduced from any Go caller by writing those files into a temp `StateDir`
  and calling `EnsureValid` with `Server: ""`.

## Updating the verification when a change is intended

1. If the intended semantics change, change the oracle first, from the new
   promise in docs, not from the code's branches: `fvSlotValid` /
   `fvRevocationApplies` and the variant tables in `fv_license_startup_test.go`.
   Add a slot or revocation variant and widen the 324 assertion in
   `TestFVOfflineStartupSoundness`.
2. If only code changes while the promise stands, run `run.sh`. A pass, or a
   failure only in the F1 states, means the check still describes the code.
3. Prove the check can still fail: temporarily break the real code (for
   example delete the device mismatch at client.go:154-156 or the expiry
   check at :157-159), run `run.sh`, confirm a new failure names the expected
   state, then revert the break.
4. Only after that, move the sync commit: `git rev-parse HEAD`, update the
   hash in this file and the blob hashes above with
   `git hash-object internal/license/<file>`.
5. Do not edit product code or weaken the property to turn the check green.
   A finding is reported, not fixed, by this skill.

## Files

- `run.sh` — the one command; sets the Go caches and runs the overlay test.
- `overlay.json` — maps the harness onto `internal/license` for that test run.
- `fv_license_startup_test.go` — the bounded exhaustive harness and oracle.
- `KNOWN-FINDINGS.md` — F1: the current availability counterexample.
- `PROOF.md`, `proof/` — the baseline, scratch-break and revert runs.
- `.cache/` — Go toolchain and build cache made by `run.sh` (gitignored).
