# Proof that the check can fail (2026-12-20)

Run from the repo root at HEAD `7a85418a77992ef33ee3864f31f039c8f2c80d77`, with
`internal/license` at its HEAD content. Raw transcripts are in `proof/`.

## 1. Baseline — follow the skill as written

```
bash .agents/skills/license-offline-startup-verification/run.sh   # exit 1
```

- `TestFVOfflineStartupSoundness` PASS: checked 324 states, want accept in 66,
  accepted 42 (the 24 difference is F1).
- `TestFVOfflineStartupAvailability` FAIL: 24 violations (F1, already reported).
- `TestFVCheckRevocationsDirect` PASS.

Transcript: `proof/baseline.txt`.

## 2. Scratch break — remove a check the property depends on

In `internal/license/client.go`, `verifyCached` lines 154-156, removed:

```go
	if tok.DeviceID != "" && c.cfg.DeviceID != "" && tok.DeviceID != c.cfg.DeviceID {
		return Status{}, fmt.Errorf("%w: token is for device %q, this machine is %q", ErrMismatch, tok.DeviceID, c.cfg.DeviceID)
	}
```

Then ran the same one command. Exit 1, and the soundness test now fails:

```
--- FAIL: TestFVOfflineStartupSoundness
soundness: checked 324 offline startup states, want accept in 66, accepted 77
SOUNDNESS: offline restart ACCEPTED an activation that is not valid: cache=absent file=wrong-device revocations=absent
... 31 SOUNDNESS violations
--- FAIL: TestFVOfflineStartupAvailability  (20 violations, 4 fewer than baseline)
```

The new failure names `wrong-device` states and an accepted count of 77 (42
before), so the break is caught by the property, not by compilation noise.
Transcript: `proof/scratch-break.txt`.

## 3. Revert — back to the documented baseline

`git checkout -- internal/license/client.go`; sha256 of the file confirmed
back to `636c054bf9ceb28df2fef4602589250033e5afd4c325a5b2c2dc2b757433edd5`;
`git status --short internal/license` empty. Reran the one command: exit 1,
exactly the baseline summary (soundness PASS 66 want / 42 accepted,
availability FAIL 24, direct revocation PASS); only test durations differ.
Transcript: `proof/after-revert.txt`.
