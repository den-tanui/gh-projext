# gh-projects TUI Design Spec

**Date:** 2026-08-15
**Status:** Draft
**Extension name:** `gh projects`

## Overview

A GitHub CLI extension that renders GitHub Projects (v2) as a terminal UI with kanban board and spreadsheet table views. Built in Go with the Charm ecosystem (Bubble Tea, Lip Gloss, Bubbles). Keyboard-driven interactive navigation for moving cards, editing fields, and managing multiple projects.

## Goals

- Render GitHub Projects (v2) in a fast, keyboard-driven TUI
- Support both Board (kanban) and Table (spreadsheet) views
- Interactive card movement, field editing, and item management
- Persistent disk cache for fast repeat loads
- Multi-project switching from within the TUI
- Discoverable keyboard shortcuts via action palette

## Non-Goals

- Mouse/drag-and-drop support
- GitHub Projects v1 (classic) support
- Creating/deleting entire projects (view and manage items only)
- Real-time collaboration indicators

## Architecture

### Directory Structure

```
gh-projects/
├── cmd/
│   └── main.go                 # Entry point, gh extension bootstrap
├── internal/
│   ├── api/
│   │   ├── client.go           # gh CLI GraphQL client wrapper
│   │   ├── queries.go          # GraphQL query/mutation strings
│   │   └── types.go            # GitHub API response types
│   ├── cache/
│   │   ├── cache.go            # Persistent disk cache (JSON files)
│   │   └── keys.go             # Cache key derivation
│   ├── model/
│   │   ├── project.go          # Project, Item, Field domain types
│   │   └── state.go            # App-level state (sessions, active project)
│   ├── ui/
│   │   ├── root.go             # RootModel — header + content + statusline
│   │   ├── header/
│   │   │   └── header.go       # HeaderModel — project name, view tabs
│   │   ├── picker/
│   │   │   └── picker.go       # ProjectPickerModel — interactive project list
│   │   ├── board/
│   │   │   ├── board.go        # BoardModel — kanban column layout
│   │   │   ├── column.go       # ColumnModel — single column with cards
│   │   │   └── card.go         # Card rendering
│   │   ├── table/
│   │   │   ├── table.go        # TableModel — spreadsheet view
│   │   │   └── columns.go      # Column definitions and rendering
│   │   ├── statusline/
│   │   │   └── statusline.go   # StatuslineModel — stats, help
│   │   ├── palette/
│   │   │   └── palette.go      # Action palette (tiki-style ? menu)
│   │   └── styles/
│   │       └── theme.go        # Lip Gloss theme, colors, spacing
│   └── keys/
│       └── keys.go             # Key bindings definition
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

### Model Hierarchy

```
RootModel
├── HeaderModel        (persistent, updates on project/view change)
├── ContentModel       (swapped via tea.Cmd messages)
│   ├── ProjectPickerModel
│   ├── BoardModel
│   └── TableModel
├── StatuslineModel    (persistent, receives stats from content)
└── PaletteModel       (overlay, toggled by ? key)
```

Each model is an independent `tea.Model`. The `RootModel` owns the active content model and swaps it via messages. No model directly calls another — all communication is through `tea.Msg` types.

### Message Flow

```
User presses key
  → RootModel.Update()
    → routes to active content model
    → content returns tea.Cmd (API call, state change, etc.)
    → tea.Cmd executes, returns tea.Msg
    → RootModel.Update() processes msg
    → may swap content model, update header, update statusline
```

## Views

### Project Picker

Interactive list of available projects. Fetched via `gh api` or GraphQL.

**Layout:**
```
Select a project
┌──────────────────────────────────────────┐
│ > project-board   myorg/team-sprint  #12 │
│   roadmap         myorg/product      #8  │
│   bug-tracker     myorg/engineering  #45 │
└──────────────────────────────────────────┘
```

**Keybindings:**
- `↑/↓` or `j/k` — navigate
- `Enter` — select project, load Board view
- `/` — filter projects by name
- `q` — quit

### Board View (Kanban)

Columns represent field values (typically Status). Cards show issue/PR title, assignee, labels, priority.

**Layout:**
```
project-board                        [Board] [Table]    ?
┌──────────┬──────────┬──────────┬──────────┐
│ Backlog  │ Todo     │ In Prog  │ Done     │
├──────────┼──────────┼──────────┼──────────┤
│ #12 Add  │ #8 Fix   │ #15 Refa │ #3 Deplo │
│   auth   │   bug    │   ctor   │   y      │
│ @alice   │ @bob     │ @alice   │ @charlie │
│ 🔴 high  │ 🟡 med   │ 🔴 high  │ 🟢 low   │
├──────────┼──────────┼──────────┼──────────┤
│ #20 Doc  │          │ #22 Test │          │
│   update │          │   suite  │          │
│ @dave    │          │ @eve     │          │
│ 🟢 low   │          │ 🟡 med   │          │
└──────────┴──────────┴──────────┴──────────┘
```

**Keybindings:**
- `←/→` or `h/l` — move between columns
- `↑/↓` or `j/k` — move between cards in column
- `Shift+←/→` — move selected card to adjacent column (mutates via API)
- `Enter` — open card detail (future)
- `e` — edit focused card's status field
- `Tab` — cycle through editable fields on card
- `/` — filter cards in current view
- `v` — switch to Table view
- `?` — open action palette

### Table View (Spreadsheet)

All items as rows, fields as sortable columns.

**Layout:**
```
project-board                        [Board] [Table]    ?
┌─────┬──────────┬─────────┬──────────┬───────┐
│  #  │ Title    │ Status  │ Assignee │ Prior │
├─────┼──────────┼─────────┼──────────┼───────┤
│ >12 │ Add auth │ Todo    │ @alice   │ high  │
│  15 │ Refactor│ In Prog │ @alice   │ high  │
│   8 │ Fix bug  │ Todo    │ @bob     │ med   │
│  22 │ Test sui │ In Prog │ @eve     │ med   │
│   3 │ Deploy   │ Done    │ @charlie │ low   │
│  20 │ Doc upd  │ Backlog │ @dave    │ low   │
└─────┴──────────┴─────────┴──────────┴───────┘
```

**Keybindings:**
- `↑/↓` or `j/k` — navigate rows
- `←/→` — move between columns
- `Enter` — open card detail (future)
- `s` — sort by focused column (toggle asc/desc)
- `e` — edit focused cell
- `v` — switch to Board view
- `/` — filter/search items
- `?` — open action palette

## Data Model

```go
// Project represents a GitHub Projects v2 project
type Project struct {
    ID       string
    Number   int
    Title    string
    Owner    string  // org or user
    OwnerType string // "org" or "user"
    Closed   bool
    Fields   []ProjectField
    Items    []ProjectItem
}

// ProjectField is a single field definition
type ProjectField struct {
    ID       string
    Name     string
    Type     FieldType  // SINGLE_SELECT, TEXT, NUMBER, DATE, etc.
    Options  []FieldOption
}

// FieldOption is a selectable option for SINGLE_SELECT fields
type FieldOption struct {
    ID    string
    Name  string
    Color string  // hex color for display
}

// ProjectItem is a single item (issue, PR, or draft)
type ProjectItem struct {
    ID         string
    Number     int
    Title      string
    Type       string  // "Issue" or "PullRequest"
    State      string  // OPEN, CLOSED
    URL        string
    Assignees  []string
    Labels     []string
    FieldValues map[string]string  // fieldID -> value
}
```

### Field Value Resolution

Single-select fields store the option ID. The TUI resolves to display name/color using the field definition. Other field types (text, number, date) display raw values.

## Cache Layer

Persistent JSON files in `~/.cache/gh-projects/` (XDG-compliant).

```
~/.cache/gh-projects/
├── projects/
│   ├── {owner}_{number}.json    # Cached project data
│   └── index.json               # List of known projects with timestamps
└── config.json                  # Cache settings, TTL
```

**Cache strategy:**
- On load: read from disk if fresh (< 5 minutes), else fetch from API
- After mutation: write updated item data to disk immediately
- Manual refresh: `R` key forces API fetch and cache update
- Cache invalidation: project items change on mutation, full project re-fetch on `R`

**Cache file size:** ~50KB per project with 100 items. Acceptable for disk.

## API Layer

Uses `gh api` subprocess calls or the `gh` GraphQL client directly. GraphQL is preferred for batch fetching.

**Core queries:**
1. `FetchProjects(owner)` — list projects for an org/user
2. `FetchProject(owner, number)` — full project with fields and items
3. `MoveItemToField(projectID, itemId, fieldId, optionId)` — move card between columns
4. `UpdateItemField(projectID, itemId, fieldId, value)` — edit a field value

**Rate limiting:** GitHub GraphQL API allows 5,000 points/hour. Each query costs ~1 point. Cache reduces API calls.

## Multi-Project Sessions

Projects are loaded lazily. The TUI maintains a session state:

```go
type Session struct {
    ActiveProject int              // index into Projects
    Projects      []*LoadedProject // loaded project data
    ViewMode      ViewMode         // Board or Table
}

type LoadedProject struct {
    Project    *model.Project
    ViewMode   ViewMode
    ScrollPos  int
    SelectedID string
}
```

- `Ctrl+Tab` — cycle to next loaded project
- `Ctrl+Shift+Tab` — cycle to previous
- Projects stay loaded in memory for the session lifetime
- Cache provides persistence across TUI restarts

## Theming

Lip Gloss styles for consistent appearance:

```go
var theme = struct {
    Border      lipgloss.Border
    ColumnGap   int
    CardPadding lipgloss.Style
    HeaderStyle lipgloss.Style
    SelectedStyle lipgloss.Style
    MutedStyle  lipgloss.Style
    AccentColor lipgloss.Color
}{
    Border:      lipgloss.RoundedBorder(),
    ColumnGap:   2,
    CardPadding: lipgloss.NewStyle().Padding(0, 1),
    HeaderStyle: lipgloss.NewStyle().Bold(true),
    SelectedStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("170")).Bold(true),
    MutedStyle:  lipgloss.NewStyle().Foreground(lipgloss.Color("243")),
    AccentColor: lipgloss.Color("170"),
}
```

Adapts to terminal background. No explicit dark/light mode toggle — Lip Gloss handles terminal detection.

## Action Palette

`?` key opens a floating overlay showing available actions for the current view:

```
Actions                          Board View
─────────────────────────────────────────────
↑/↓    Navigate cards
←/→    Switch columns
S+←→   Move card to column
e      Edit card field
/      Filter
v      Switch to Table
R      Refresh from API
?      Close palette
q      Quit
```

Follows tiki's palette pattern — context-sensitive, shows only relevant actions.

## Keyboard Shortcuts Summary

| Key | Action |
|-----|--------|
| `j/k` or `↑/↓` | Navigate up/down |
| `h/l` or `←/→` | Navigate left/right (columns) |
| `Shift+←/→` | Move card to adjacent column |
| `Enter` | Select/open item |
| `e` | Edit focused field |
| `Tab` | Cycle editable fields |
| `v` | Toggle Board/Table view |
| `/` | Search/filter |
| `s` | Sort column (Table) |
| `R` | Refresh from API |
| `?` | Open action palette |
| `Esc` | Close palette / cancel edit |
| `Ctrl+Tab` | Switch to next project |
| `q` | Quit |

## gh Extension Setup

The extension registers as `gh projects`:

```
gh extension install <owner>/gh-projects
# or
go build -o gh-projects ./cmd && gh extension install ./gh-projects
```

**Entry point (`cmd/main.go`):**
- Parses gh extension arguments
- If no arguments: launch interactive TUI (project picker)
- If arguments provided: parse project reference for direct access

## Dependencies

```go
require (
    github.com/charmbracelet/bubbletea    // TUI framework
    github.com/charmbracelet/lipgloss     // Styling
    github.com/charmbracelet/bubbles      // Reusable components (list, textinput, viewport)
    github.com/cli/go-gh/v2              // GitHub CLI integration
)
```

## Implementation Phases

### Phase 1: Foundation
- Project structure, go.mod, entry point
- gh API client (GraphQL queries)
- Cache layer (read/write/invalidate)
- Project picker view

### Phase 2: Board View
- Board model with kanban columns
- Column and card rendering
- Keyboard navigation (move between columns/cards)
- Card movement mutation (Shift+arrow)

### Phase 3: Table View
- Table model with sortable columns
- Row navigation and cell display
- Sort toggle per column
- View switching (v key)

### Phase 4: Interactivity
- Field editing (single-select cycling)
- Action palette (? overlay)
- Filter/search
- Multi-project sessions (Ctrl+Tab)

### Phase 5: Polish
- Theme refinement
- Error handling and retry
- README and help text
- gh extension packaging

## Error Handling

**API failures:** Show an inline error toast at the bottom of the screen (red text, auto-dismiss after 3s). Provide `R` retry key. Never crash the TUI on transient errors.

**Auth errors:** If `gh auth status` fails, print a clear message directing user to `gh auth login` and exit.

**Empty states:** When a project has no items or no fields, show a helpful message in the content area ("No items yet. Press `n` to add one" — future phase).

**Cache corruption:** If a cached JSON file fails to parse, delete it silently and re-fetch from API.

## Open Questions

1. **Card detail view:** Phase 5+ or skip for v1? A card detail panel showing full issue/PR body would require a `DetailModel` — defer to keep scope manageable.
2. **Draft items:** GitHub Projects supports draft items. Include in v1 or treat as future work?
3. **Custom fields beyond Status:** The design supports any SINGLE_SELECT field as columns. Should Board view let users choose which field defines columns, or auto-detect from the project's first SINGLE_SELECT field?
