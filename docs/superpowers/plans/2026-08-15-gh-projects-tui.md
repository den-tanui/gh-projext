# gh-projects TUI Implementation Plan

## TL;DR

> **Quick Summary:** Build `gh-projects`, a GitHub CLI extension that renders GitHub Projects (v2) as an interactive TUI with kanban board and spreadsheet table views. TDD-first approach — write failing tests before every implementation. Each task is a separate git branch merged to main after completion.
>
> **Deliverables:**
> - GitHub CLI extension (`gh projects`) with interactive project selection
> - Board view (kanban columns) and Table view (spreadsheet)
> - Keyboard navigation, card movement, field editing, context actions
> - Persistent disk caching, multi-project switching
> - Comprehensive test suite (model-level + integration smoke tests)
>
> **Estimated Effort:** Medium-Large
> **Execution:** Sequential — one task at a time, each on its own branch
> **Critical Path:** T1 → T2 → ... → T13 → F1/F2/F3

---

## Context

### Original Request
User wants a GitHub CLI extension that renders GitHub Projects (v2) as an interactive TUI with two view modes: kanban board and spreadsheet table. Key features: keyboard navigation, card movement between columns, field editing, project selection, multi-project support, and persistent caching.

### Interview Summary
**Key Discussions:**
- Views are pages (not tabs) — switchable with `v` keybinding, rendered on demand
- Interactive keyboard-based navigation — no mouse support
- Project selection via interactive picker on launch
- Caching: persistent disk cache with 5-min TTL
- Multi-project: `Ctrl+Tab` / `Ctrl+Shift+Tab` for switching

**Research Findings:**
- gh-dash reference: 40+ files studied, key patterns extracted
- Bubble Tea v2 (`charm.land/bubbletea/v2`) — not v1
- Lip Gloss v2 (`charm.land/lipgloss/v2`) — not v1
- Bubbles v2 (`charm.land/bubbles/v2`) — not v1
- `shurcooL/graphql` for type-safe GraphQL queries
- `go-gh/v2` for GitHub CLI integration

### Self-Review
- Architecture: shared context, component-based, view interfaces ✓
- TDD: tests-first for all tasks ✓
- Testing: model-level tests (fast, TDD) + tuistory integration smoke tests ✓

---

## Work Objectives

### Core Objective
Build a fully functional GitHub CLI extension that renders GitHub Projects as an interactive TUI with board and table views, using TDD methodology throughout.

### Concrete Deliverables
- `gh` CLI extension binary (`gh-projects`)
- Board view (kanban columns with card movement)
- Table view (spreadsheet with sorting/filtering)
- Action palette (`?` key)
- Persistent disk cache
- Multi-project switching
- Test suite covering all components

### Definition of Done
- [ ] `go build` produces working binary
- [ ] `gh projects` launches interactive picker
- [ ] Board view renders columns with cards
- [ ] Table view renders spreadsheet
- [ ] `v` switches between views
- [ ] `?` opens action palette
- [ ] Arrow keys navigate, Enter selects
- [ ] `Ctrl+Tab` switches projects
- [ ] Cache persists across sessions
- [ ] All tests pass: `go test ./...`
- [ ] TUI smoke tests pass via tuistory

### Must Have
- Charm v2 imports (`charm.land/` not `github.com/charmbracelet/`)
- Shared `ProgramContext` across all components
- Type-safe GraphQL via `shurcooL/graphql`
- TDD: tests written before implementation
- Component-based architecture
- View interfaces (Board/Tabler/View interfaces)
- Theme system (tokyonight, catppuccin, default)
- Dedicated footer component
- Cobra CLI structure

### Must NOT Have
- V1 Charm imports (`github.com/charmbracelet/bubbletea`)
- Raw `gh api graphql` subprocess calls
- Tab-based view switching (views are pages)
- Mouse support
- Argument-based project selection
- Generic "view both modes" interface (each view has its own interface)

---

## Verification Strategy

> **ZERO HUMAN INTERVENTION** — ALL verification is agent-executed.

### Test Decision
- **Infrastructure exists:** NO (fresh Go project)
- **Automated tests:** YES (TDD — model-level + integration)
- **Framework:** `go test` + `testify/require` for model-level; tuistory for integration smoke tests
- **TDD Approach:** Write failing test → implement → pass → commit → merge branch

### QA Policy
Every task includes agent-executed QA scenarios.
Evidence saved to `.tmp/qa/task-{N}/`.

- **Model-level tests:** `go test ./...` — fast, deterministic
- **Integration smoke tests:** tuistory — spawn real PTY, send keystrokes, verify output

---

## Execution Strategy

### Branch-Per-Task Workflow

Each task follows this exact sequence:

```
1. git checkout main
2. git checkout -b task/{N}-{slug}
3. [Write failing tests]
4. [Implement to pass]
5. go test ./...
6. git add -A && git commit -m "{commit message}"
7. git checkout main
8. git merge task/{N}-{slug} --no-ff
9. git branch -d task/{N}-{slug}
```

**NO task starts until the previous task's branch is merged to main.**
**NO parallel execution — strictly sequential.**

### Task Sequence (Dependency-Ordered)

```
T1: Project Scaffolding ───────────────────────────────→ merge
T2: Theme System ───────────────────────────────────────→ merge (depends on T1)
T3: Cache System ───────────────────────────────────────→ merge (depends on T1)
T4: GraphQL Type Definitions ───────────────────────────→ merge (depends on T1)
T5: API Client ─────────────────────────────────────────→ merge (depends on T3, T4)
T6: Shared Context + Styles ────────────────────────────→ merge (depends on T1, T2)
T7: Card Component ─────────────────────────────────────→ merge (depends on T6)
T8: Footer Component ───────────────────────────────────→ merge (depends on T6)
T9: Action Palette ─────────────────────────────────────→ merge (depends on T6)
T10: Board View ────────────────────────────────────────→ merge (depends on T5, T6, T7)
T11: Table View ────────────────────────────────────────→ merge (depends on T5, T6)
T12: Project Picker ────────────────────────────────────→ merge (depends on T5, T6)
T13: Main App + View Switching ──────────────────────────→ merge (depends on ALL)
F1: Build + Test ───────────────────────────────────────→ parallel with F2, F3
F2: Code Review ────────────────────────────────────────→ parallel with F1, F3
F3: Scope Fidelity Check ───────────────────────────────→ parallel with F1, F2
```

**Critical Path:** T1 → T6 → T7 → T13 → F1/F2/F3
**Total Tasks:** 13 implementation + 3 verification = 16

### Agent Dispatch Summary

- **T1-T13:** One at a time, sequentially → `general-purpose`
- **F1-F3:** Parallel after T13 → `general-purpose`

---

## TODOs

---

## Final Verification Wave (MANDATORY — after ALL implementation tasks)

> 3 review agents run in PARALLEL. ALL must APPROVE. Rejection → fix → re-run.

- [ ] F1. **Build + Test** — `general-purpose`
  Run `go build ./...` and `go test ./...`. Fix compilation errors or test failures. Save build output to `.tmp/qa/final-build/build.log`. If any compilation error or test failure → REJECT immediately with full error output.
  Output: `Build: [PASS/FAIL] | Tests: [N pass/N fail] | VERDICT`

- [ ] F2. **Code Review** — `general-purpose`
  Review all changed files. Check for: debug prints, hardcoded values, unused imports, TODO/FIXME comments, security issues (hardcoded tokens). Save results to `.tmp/qa/final-review/review.json`. Issue count = 0 → APPROVE; any issues → REJECT with details.
  Output: `Issues: [N] | VERDICT`

- [ ] F3. **Scope Fidelity Check** — `general-purpose`
  Verify all "Must Have" items are implemented and all "Must NOT Have" items are absent. Check every file touches only its assigned task scope. Save results to `.tmp/qa/final-scope/scope.json`. All checks pass → APPROVE; any violation → REJECT with details.
  Output: `Scope: [CLEAN/VIOLATIONS] | VERDICT`

---

## Commit Strategy

| Task | Branch | Commit Message | Files |
|------|--------|----------------|-------|
| T1 | `task/1-scaffold` | `feat: scaffold gh-projects extension with go module` | go.mod, go.sum, .gitignore, cmd/root.go, main.go |
| T2 | `task/2-theme` | `feat: add theme system with built-in themes` | internal/tui/theme/ |
| T3 | `task/3-cache` | `feat: add persistent disk cache` | internal/cache/ |
| T4 | `task/4-graphql-types` | `feat: add GraphQL type definitions` | internal/api/types.go |
| T5 | `task/5-api-client` | `feat: add GitHub Projects API client` | internal/api/client.go |
| T6 | `task/6-context` | `feat: add shared context and theme styles` | internal/tui/context/ |
| T7 | `task/7-card` | `feat: add card component with tests` | internal/tui/components/card/ |
| T8 | `task/8-footer` | `feat: add footer component with tests` | internal/tui/components/footer/ |
| T9 | `task/9-actions` | `feat: add action palette component with tests` | internal/tui/components/actions/ |
| T10 | `task/10-board` | `feat: add board view with tests` | internal/tui/board/ |
| T11 | `task/11-table` | `feat: add table view with tests` | internal/tui/table/ |
| T12 | `task/12-picker` | `feat: add project picker with tests` | internal/tui/picker/ |
| T13 | `task/13-app` | `feat: wire main app with view switching` | internal/tui/app.go |

---

## Success Criteria

### Verification Commands
```bash
go build ./...          # Expected: no errors
go test ./...           # Expected: all pass
go vet ./...            # Expected: no issues
gh projects --help      # Expected: usage information
```

### Final Checklist
- [ ] All "Must Have" present
- [ ] All "Must NOT Have" absent
- [ ] All tests pass
- [ ] TUI smoke tests pass via tuistory
- [ ] No debug prints or hardcoded values
- [ ] Clean build output
