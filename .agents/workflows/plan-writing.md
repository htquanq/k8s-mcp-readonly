---
description: Structured task planning with clear breakdowns, dependencies, and verification criteria. Use when implementing features, refactoring, or any multi-step work.
---

# Plan Writing

## Principles

1. **Keep it SHORT** — Max 5-10 tasks. If longer than 1 page, simplify.
2. **Be SPECIFIC** — Not "Set up project" → Instead "Run `npx create-next-app`"
3. **Each task verifiable** — Clear "done" criteria per task
4. **Project-specific** — No copy-paste templates, adapt to the current task
5. **Update as you go** — Mark `[x]` when complete

## Plan Structure

```markdown
# [Task Name]

## Goal
One sentence: What are we building/fixing?

## Tasks
- [ ] Task 1: [Specific action] → Verify: [How to check]
- [ ] Task 2: [Specific action] → Verify: [How to check]
- [ ] Task 3: [Specific action] → Verify: [How to check]

## Done When
- [ ] [Main success criteria]

## Notes
[Any important considerations]
```

## Task Breakdown Rules

- Each task: 2-5 minutes of work
- One clear outcome per task
- Independently verifiable
- Dependencies identified
- Parallel work where possible
- **Verification is always LAST**

## By Project Type

**New Project:** Decide tech stack → Define MVP → Outline file structure
**Feature Addition:** Which files affected? → What deps needed? → How to verify?
**Bug Fix:** Root cause? → Which file/line? → How to test the fix?

## Verification Examples

| ❌ Vague | ✅ Specific |
|----------|------------|
| "Verify the component works" | "Run `npm run dev`, click the button, see toast" |
| "Test the API" | "`curl localhost:3000/api/users` returns 200" |
| "Check styles" | "Open browser, verify dark mode toggle works" |
