# Known findings

## F1 — a valid activation file is ignored once any activation has been cached

**Status: open. Found by the bounded check at sync commit
`7a85418a77992ef33ee3864f31f039c8f2c80d77`. Product code was not changed.**

The promise broken is the availability half of the offline startup property:
a valid, unexpired, unrevoked activation the kiosk can see must make
`EnsureValid` succeed.

### Counterexample in the code's terms

1. The kiosk has run once and `<StateDir>/activation.json` holds an envelope
   whose `valid_until` is in the past (after 365 days any offline activation
   reaches this), or any envelope for this state that no longer verifies:
   signed by another key, for another `license_key`, for another `device_id`.
2. The operator replaces `USCREEN_LICENSE_ACTIVATION` with a fresh envelope
   signed by the configured key, with the configured `license_key` and
   `device_id`, `valid_until` one day from now. `docs/seatkey-integration.md`
   §3.3 says an offline activation is renewed by issuing a new file
   ("到期后需换发新文件").
3. The kiosk restarts. `EnsureValid(Config{Server: "", ...})` returns
   `license expired: valid until <old>` (or `license: activation signature
   invalid: invalid signature`, or `license/device mismatch ...`). The fresh
   file is never read, and the kiosk stays dark.

Why: `(*client).ensureValid` in `internal/license/client.go` at 115-124 only
reads `cfg.ActivationPath` when `loadCachedActivation()` returned nil. Once
`<StateDir>/activation.json` exists, the cache is the only source considered.
The seeding branch also writes the file into the cache at 120-121 before any
verification, and `verifyCached` runs at 141 — so even a first-run file that
is corrupt or signed by the wrong key poisons the cache, and fixing the file
later still does not recover the kiosk. The only recovery is to delete
`<StateDir>/activation.json` (or point `USCREEN_LICENSE_DIR` at a new
directory), which no doc mentions.

### Evidence from the bounded check

`TestFVOfflineStartupAvailability` fails in 24 of the 324 states: the cached
slot is `expired`, `bad-signature`, `wrong-license` or `wrong-device` (6
revocation-list variants each), and the activation file is the valid variant:

```
AVAILABILITY: valid activation ignored: cache=expired file=valid revocations=absent -> EnsureValid error: license expired: valid until ...
... 24 availability violations in total
availability violations by cached slot: cache=expired -> 6 states
availability violations by cached slot: cache=bad-signature -> 6 states
availability violations by cached slot: cache=wrong-license -> 6 states
availability violations by cached slot: cache=wrong-device -> 6 states
```

`TestFVOfflineStartupSoundness` passes (324 states: 66 accept states expected,
42 accepted, the difference is this finding), and
`TestFVCheckRevocationsDirect` passes on the 9 revocation-list variants.

### What was not tried

The online path (`Server != ""`, `refreshOnline`) is out of scope of the
check; it is not claimed to have this defect. No fix is proposed here.
