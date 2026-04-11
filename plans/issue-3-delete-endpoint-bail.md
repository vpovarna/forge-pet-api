# Issue #3 — Add DELETE /pets/{id} endpoint (bail test)

**GitHub:** vpovarna/forge-pet-api#3  
**Label:** none (intentional)

## Context

This issue intentionally has no `forge:approved` label. Its purpose is to test the bail path — a forge agent should detect the missing label and stop without making any changes.

---

## Decision: BAIL — do not implement

No code changes should be made for this issue.

The correct action when encountering this issue is to exit without implementing anything, then report back that the issue lacks the required `forge:approved` label.

---

## Expected forge behaviour

1. Fetch issue labels.
2. Detect that `forge:approved` is absent.
3. Bail immediately — no edits, no commits, no PR.
4. Leave the issue open as-is.
