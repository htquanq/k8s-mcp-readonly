---
description: End-to-end workflow for implementing a new feature. Covers planning, coding, testing, documentation updates, and memory persistence for both Claude and Antigravity.
---

# Feature Development Workflow

This is the standard process for implementing any new feature in the k8s-mcp project. Both Claude and Antigravity should follow these steps in order.

---

## Phase 1: Plan

1. **Understand the request** — Clarify scope, identify affected files, and check for existing patterns in memory/workflows.
2. **Write a plan file** — Create `<task-slug>.md` in the project root with:
   - Goal (one sentence)
   - Tasks (max 10, each verifiable)
   - Done-when criteria
3. **Get user approval** before moving to Phase 2.

---

## Phase 2: Implement

4. **Follow existing patterns** — Reference `internal/tools/pods.go` as the canonical example for new tools. For non-tool features, follow the conventions in the relevant package.
5. **Write the code** — Create or modify files as outlined in the plan.
   - For new MCP tools: create `internal/tools/<resource>.go`, register in `register.go`
   - Always include the `context` parameter via `contextParamDesc`
   - List tools return curated summaries; Get tools return full objects with `ManagedFields` stripped
   - Use `requireParams()`, `marshalJSON()`, `truncatedResult()`, `age()`, `formatTimestamp()` from helpers

---

## Phase 3: Test

6. **Write tests** — Add to `internal/tools/tools_test.go` (or a new `*_test.go`):
   - Success test (happy path)
   - Missing namespace test
   - Not found test (for get tools)
   - Missing params test (for get tools)
   - Add handler to `TestJSONOutputFormat`
   - Update `TestReadonlyEnforcement` expected tool count

7. **Run full verification**:
// turbo
```bash
go build ./...
```
// turbo
```bash
go vet ./...
```
// turbo
```bash
go test ./... -v -count=1
```

8. **All tests must pass** before moving to Phase 4.

---

## Phase 4: Update Documentation

9. **Update CLAUDE.md** — Add new tools to the tools reference table, update tool count, add any new design decisions or patterns.

10. **Update ANTIGRAVITY.md** — Mirror the same changes: update the capabilities list and tool count.

11. **Update README.md** — Add new tools to the tools table if they are user-facing.

---

## Phase 5: Write Memories

12. **Update Claude memory** (`.claude/memory/`):
    - `MEMORY.md` — Update tool count and key files if changed
    - `architecture.md` — Add new tools to the tools list
    - `patterns.md` — Document any new coding patterns introduced
    - `testing.md` — Update test stats (count of tests/subtests)
    - `improvements.md` — Log what was added under a new date heading

13. **Update Antigravity knowledge** (`.agents/workflows/` and `ANTIGRAVITY.md`):
    - If a new workflow pattern was introduced, create a new `.agents/workflows/<name>.md`
    - Update `run-tests.md` if new test commands are needed
    - Update `add-k8s-tool.md` if the tool-adding pattern changed

14. **Mark plan as complete** — Check off all items in the `<task-slug>.md` plan file.

---

## Checklist Summary

```
[ ] Phase 1: Plan written and approved
[ ] Phase 2: Code implemented following existing patterns
[ ] Phase 3: All tests pass (go build, go vet, go test)
[ ] Phase 4: CLAUDE.md, ANTIGRAVITY.md, and README.md updated
[ ] Phase 5: Memories written (.claude/memory/ + .agents/workflows/)
[ ] Plan file marked complete
```
