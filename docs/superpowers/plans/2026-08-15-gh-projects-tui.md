# gh-projects TUI Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a GitHub CLI extension that renders GitHub Projects (v2) as an interactive TUI with kanban board and spreadsheet table views.

**Architecture:** Composable Bubble Tea models with a root layout managing header, swappable content (picker/board/table), and statusline. Each view is an independent `tea.Model` communicating via messages. Persistent disk cache for API responses.

**Tech Stack:** Go, Bubble Tea, Lip Gloss, Bubbles, gh CLI SDK (go-gh/v2)

**Testing Strategy:** TDD — write failing tests first, implement to pass. Unit tests via `go test`. TUI integration tests via [tuistory](https://github.com/remorses/tuistory) (terminal automation for TTY-requiring apps).

---

## File Map

```
gh-projects/
├── cmd/
│   └── main.go                     # Entry point, gh extension bootstrap
├── internal/
│   ├── api/
│   │   ├── client.go               # gh CLI GraphQL client wrapper
│   │   ├── queries.go              # GraphQL query/mutation strings
│   │   └── types.go                # GitHub API response types
│   ├── cache/
│   │   ├── cache.go                # Persistent disk cache (JSON)
│   │   └── cache_test.go           # Cache unit tests
│   ├── model/
│   │   ├── project.go              # Project, Item, Field domain types
│   │   ├── project_test.go         # Domain type tests
│   │   ├── session.go              # App session state
│   │   └── session_test.go         # Session unit tests
│   ├── ui/
│   │   ├── root.go                 # RootModel
│   │   ├── root_test.go            # Root model unit tests
│   │   ├── header.go               # HeaderModel
│   │   ├── header_test.go          # Header unit tests
│   │   ├── statusline.go           # StatuslineModel
│   │   ├── statusline_test.go      # Statusline unit tests
│   │   ├── styles.go               # Lip Gloss theme
│   │   ├── picker.go               # ProjectPickerModel
│   │   ├── picker_test.go          # Picker unit tests
│   │   ├── board.go                # BoardModel (kanban)
│   │   ├── board_test.go           # Board unit tests
│   │   ├── table.go                # TableModel (spreadsheet)
│   │   ├── table_test.go           # Table unit tests
│   │   └── palette.go              # Action palette overlay
│   │   └── palette_test.go         # Palette unit tests
│   └── keys/
│       └── keys.go                 # Key binding definitions
├── testdata/
│   └── sample_project.json         # Fixture for API tests
├── go.mod
├── go.sum
└── README.md
```

---

## Task 1: Project Scaffold and Domain Types (TDD)

**Files:**
- Create: `go.mod`
- Create: `internal/model/project.go`
- Create: `internal/model/project_test.go`
- Create: `internal/model/session.go`
- Create: `internal/model/session_test.go`
- Create: `cmd/main.go`

- [ ] **Step 1: Initialize Go module**

```bash
cd /home/projects/gh-projects
go mod init github.com/youruser/gh-projects
```

- [ ] **Step 2: Write failing tests for domain types**

Create `internal/model/project_test.go`:

```go
package model

import "testing"

func TestFieldByID(t *testing.T) {
	proj := &Project{
		Fields: []ProjectField{
			{ID: "f1", Name: "Status", Type: FieldSingleSelect},
			{ID: "f2", Name: "Priority", Type: FieldSingleSelect},
		},
	}

	got := proj.FieldByID("f1")
	if got == nil {
		t.Fatal("FieldByID returned nil for existing field")
	}
	if got.Name != "Status" {
		t.Errorf("FieldByID returned wrong field: got %q, want %q", got.Name, "Status")
	}

	if proj.FieldByID("nonexistent") != nil {
		t.Error("FieldByID should return nil for nonexistent field")
	}
}

func TestFieldByName(t *testing.T) {
	proj := &Project{
		Fields: []ProjectField{
			{ID: "f1", Name: "Status", Type: FieldSingleSelect},
		},
	}

	got := proj.FieldByName("Status")
	if got == nil {
		t.Fatal("FieldByName returned nil for existing field")
	}
	if got.ID != "f1" {
		t.Errorf("FieldByName returned wrong field: got ID %q, want %q", got.ID, "f1")
	}

	if proj.FieldByName("nonexistent") != nil {
		t.Error("FieldByName should return nil for nonexistent field")
	}
}

func TestItemsByFieldGroups(t *testing.T) {
	proj := &Project{
		Fields: []ProjectField{
			{
				ID:   "f1",
				Name: "Status",
				Type: FieldSingleSelect,
				Options: []FieldOption{
					{ID: "opt1", Name: "Todo"},
					{ID: "opt2", Name: "Done"},
				},
			},
		},
		Items: []ProjectItem{
			{ID: "i1", Title: "Task 1", FieldValues: map[string]string{"f1": "opt1"}},
			{ID: "i2", Title: "Task 2", FieldValues: map[string]string{"f1": "opt2"}},
			{ID: "i3", Title: "Task 3", FieldValues: map[string]string{"f1": "opt1"}},
			{ID: "i4", Title: "Task 4", FieldValues: map[string]string{}},
		},
	}

	groups := proj.ItemsByFieldGroups("f1")

	if len(groups["Todo"]) != 2 {
		t.Errorf("Expected 2 items in Todo, got %d", len(groups["Todo"]))
	}
	if len(groups["Done"]) != 1 {
		t.Errorf("Expected 1 item in Done, got %d", len(groups["Done"]))
	}
	if len(groups["(none)"]) != 1 {
		t.Errorf("Expected 1 item in (none), got %d", len(groups["(none)"]))
	}
}

func TestItemsByFieldGroupsEmptyField(t *testing.T) {
	proj := &Project{
		Fields: []ProjectField{},
		Items:  []ProjectItem{},
	}

	groups := proj.ItemsByFieldGroups("nonexistent")
	if len(groups) != 0 {
		t.Errorf("Expected empty groups, got %d", len(groups))
	}
}
```

- [ ] **Step 3: Run tests to verify they fail**

Run: `go test ./internal/model/ -v`
Expected: FAIL — "undefined: Project", "undefined: ProjectField", etc.

- [ ] **Step 4: Implement domain types to pass tests**

Create `internal/model/project.go`:

```go
package model

// FieldType represents a GitHub Projects field type
type FieldType string

const (
	FieldSingleSelect FieldType = "SINGLE_SELECT"
	FieldText         FieldType = "TEXT"
	FieldNumber       FieldType = "NUMBER"
	FieldDate         FieldType = "DATE"
	FieldIteration    FieldType = "ITERATION"
	FieldURL          FieldType = "URL"
	FieldUser         FieldType = "USER"
	FieldLabels       FieldType = "LABELS"
)

// FieldOption is a selectable option for SINGLE_SELECT fields
type FieldOption struct {
	ID    string
	Name  string
	Color string
}

// ProjectField is a single field definition
type ProjectField struct {
	ID      string
	Name    string
	Type    FieldType
	Options []FieldOption
}

// ProjectItem is a single item (issue, PR, or draft)
type ProjectItem struct {
	ID          string
	Number      int
	Title       string
	Type        string // "Issue" or "PullRequest"
	State       string // OPEN, CLOSED
	URL         string
	Assignees   []string
	Labels      []string
	FieldValues map[string]string // fieldID -> value (option ID for single-select)
}

// Project represents a GitHub Projects v2 project
type Project struct {
	ID        string
	Number    int
	Title     string
	Owner     string
	OwnerType string // "org" or "user"
	Closed    bool
	Fields    []ProjectField
	Items     []ProjectItem
}

// FieldByID returns the field with the given ID, or nil if not found
func (p *Project) FieldByID(id string) *ProjectField {
	for i := range p.Fields {
		if p.Fields[i].ID == id {
			return &p.Fields[i]
		}
	}
	return nil
}

// FieldByName returns the field with the given name, or nil if not found
func (p *Project) FieldByName(name string) *ProjectField {
	for i := range p.Fields {
		if p.Fields[i].Name == name {
			return &p.Fields[i]
		}
	}
	return nil
}

// ItemsByFieldGroups groups items by a field's option values
// Returns map of optionName -> []ProjectItem
func (p *Project) ItemsByFieldGroups(fieldID string) map[string][]ProjectItem {
	groups := make(map[string][]ProjectItem)
	field := p.FieldByID(fieldID)
	if field == nil {
		return groups
	}

	// Initialize groups with all options
	for _, opt := range field.Options {
		groups[opt.Name] = []ProjectItem{}
	}

	// Group items
	for _, item := range p.Items {
		val, ok := item.FieldValues[fieldID]
		if !ok {
			groups["(none)"] = append(groups["(none)"], item)
			continue
		}

		optName := val
		for _, opt := range field.Options {
			if opt.ID == val {
				optName = opt.Name
				break
			}
		}
		groups[optName] = append(groups[optName], item)
	}

	return groups
}
```

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test ./internal/model/ -v`
Expected: PASS — all 4 tests pass

- [ ] **Step 6: Write failing tests for session**

Create `internal/model/session_test.go`:

```go
package model

import "testing"

func TestSessionActiveEmpty(t *testing.T) {
	s := &Session{}
	if s.Active() != nil {
		t.Error("Active() should return nil for empty session")
	}
}

func TestSessionActiveOutOfBounds(t *testing.T) {
	s := &Session{
		ActiveIndex: 5,
		Projects:    []*LoadedProject{{}},
	}
	if s.Active() != nil {
		t.Error("Active() should return nil for out-of-bounds index")
	}
}

func TestSessionActive(t *testing.T) {
	proj := &Project{Title: "Test"}
	s := &Session{
		ActiveIndex: 0,
		Projects:    []*LoadedProject{{Project: proj}},
	}
	if s.Active() == nil {
		t.Fatal("Active() returned nil for valid session")
	}
	if s.Active().Project.Title != "Test" {
		t.Errorf("Active() returned wrong project: got %q, want %q", s.Active().Project.Title, "Test")
	}
}

func TestSessionNextProject(t *testing.T) {
	s := &Session{
		ActiveIndex: 0,
		Projects:    []*LoadedProject{{}, {}, {}},
	}
	s.NextProject()
	if s.ActiveIndex != 1 {
		t.Errorf("NextProject: got index %d, want 1", s.ActiveIndex)
	}
	s.NextProject()
	s.NextProject()
	if s.ActiveIndex != 0 {
		t.Errorf("NextProject should wrap: got index %d, want 0", s.ActiveIndex)
	}
}

func TestSessionPrevProject(t *testing.T) {
	s := &Session{
		ActiveIndex: 1,
		Projects:    []*LoadedProject{{}, {}, {}},
	}
	s.PrevProject()
	if s.ActiveIndex != 0 {
		t.Errorf("PrevProject: got index %d, want 0", s.ActiveIndex)
	}
	s.PrevProject()
	if s.ActiveIndex != 2 {
		t.Errorf("PrevProject should wrap: got index %d, want 2", s.ActiveIndex)
	}
}

func TestSessionAddProject(t *testing.T) {
	s := &Session{}
	s.AddProject(&LoadedProject{Project: &Project{Title: "P1"}})
	s.AddProject(&LoadedProject{Project: &Project{Title: "P2"}})
	if len(s.Projects) != 2 {
		t.Errorf("Expected 2 projects, got %d", len(s.Projects))
	}
}
```

- [ ] **Step 7: Run tests to verify they fail**

Run: `go test ./internal/model/ -v -run TestSession`
Expected: FAIL — "undefined: Session", "undefined: LoadedProject"

- [ ] **Step 8: Implement session to pass tests**

Create `internal/model/session.go`:

```go
package model

// ViewMode represents the current view mode
type ViewMode string

const (
	BoardView ViewMode = "board"
	TableView ViewMode = "table"
)

// ViewModeFromStr returns ViewMode from string, defaulting to BoardView
func ViewModeFromStr(s string) ViewMode {
	if s == "table" {
		return TableView
	}
	return BoardView
}

// LoadedProject holds a project and its UI state
type LoadedProject struct {
	Project    *Project
	ViewMode   ViewMode
	ScrollPos  int
	SelectedID string
}

// Session holds all loaded projects and the active index
type Session struct {
	ActiveIndex int
	Projects    []*LoadedProject
}

// Active returns the currently active LoadedProject, or nil
func (s *Session) Active() *LoadedProject {
	if s.ActiveIndex < 0 || s.ActiveIndex >= len(s.Projects) {
		return nil
	}
	return s.Projects[s.ActiveIndex]
}

// AddProject adds a loaded project to the session
func (s *Session) AddProject(lp *LoadedProject) {
	s.Projects = append(s.Projects, lp)
}

// NextProject cycles to the next project
func (s *Session) NextProject() {
	if len(s.Projects) > 0 {
		s.ActiveIndex = (s.ActiveIndex + 1) % len(s.Projects)
	}
}

// PrevProject cycles to the previous project
func (s *Session) PrevProject() {
	if len(s.Projects) > 0 {
		s.ActiveIndex = (s.ActiveIndex - 1 + len(s.Projects)) % len(s.Projects)
	}
}
```

- [ ] **Step 9: Run tests to verify they pass**

Run: `go test ./internal/model/ -v`
Expected: PASS — all tests pass

- [ ] **Step 10: Create minimal entry point**

Create `cmd/main.go`:

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("gh-projects: coming soon")
	os.Exit(0)
}
```

- [ ] **Step 11: Verify build**

Run: `go build ./cmd/`
Expected: BUILD SUCCESS

- [ ] **Step 12: Commit**

```bash
git add go.mod cmd/main.go internal/
git commit -m "feat: scaffold project with domain types (TDD)"
```

---

## Task 2: API Client and Types (TDD)

**Files:**
- Create: `internal/api/types.go`
- Create: `internal/api/queries.go`
- Create: `internal/api/client.go`
- Create: `testdata/sample_project.json`

- [ ] **Step 1: Create API response types**

Create `internal/api/types.go`:

```go
package api

// These types mirror the GitHub GraphQL API response structures

type ProjectV2Response struct {
	Organization *struct {
		ProjectV2 ProjectNode `json:"projectV2"`
	} `json:"organization,omitempty"`
	User *struct {
		ProjectV2 ProjectNode `json:"projectV2"`
	} `json:"user,omitempty"`
}

type ProjectNode struct {
	ID       string `json:"id"`
	Number   int    `json:"number"`
	Title    string `json:"title"`
	Closed   bool   `json:"closed"`
	Owner    struct {
		Type string `json:"__typename"`
	} `json:"owner"`
	Fields struct {
		Nodes []FieldNode `json:"nodes"`
	} `json:"fields"`
	Items struct {
		Nodes    []ItemNode `json:"nodes"`
		PageInfo struct {
			HasNextPage bool   `json:"hasNextPage"`
			EndCursor   string `json:"endCursor"`
		} `json:"pageInfo"`
	} `json:"items"`
}

type FieldNode struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Options []struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Color string `json:"color"`
	} `json:"options,omitempty"`
}

type ItemNode struct {
	ID       string `json:"id"`
	Type     string `json:"__typename"`
	Content  struct {
		Issue *struct {
			Number    int    `json:"number"`
			Title     string `json:"title"`
			State     string `json:"state"`
			URL       string `json:"url"`
			Assignees struct {
				Nodes []struct {
					Login string `json:"login"`
				} `json:"nodes"`
			} `json:"assignees"`
			Labels struct {
				Nodes []struct {
					Name string `json:"name"`
				} `json:"nodes"`
			} `json:"labels"`
		} `json:"issue,omitempty"`
		PullRequest *struct {
			Number    int    `json:"number"`
			Title     string `json:"title"`
			State     string `json:"state"`
			URL       string `json:"url"`
			Assignees struct {
				Nodes []struct {
					Login string `json:"login"`
				} `json:"nodes"`
			} `json:"assignees"`
			Labels struct {
				Nodes []struct {
					Name string `json:"name"`
				} `json:"nodes"`
			} `json:"labels"`
		} `json:"pullRequest,omitempty"`
	} `json:"content"`
	FieldValues struct {
		Nodes []FieldValueNode `json:"nodes"`
	} `json:"fieldValues"`
}

type FieldValueNode struct {
	Field struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Type string `json:"type"`
	} `json:"field"`
	Name   string  `json:"name,omitempty"`
	Text   string  `json:"text,omitempty"`
	Number *float64 `json:"number,omitempty"`
	Date   string  `json:"date,omitempty"`
	SingleSelectOption struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Color string `json:"color"`
	} `json:"singleSelectOption,omitempty"`
}

type ProjectListResponse struct {
	Organization *struct {
		ProjectsV2 struct {
			Nodes []struct {
				ID     string `json:"id"`
				Number int    `json:"number"`
				Title  string `json:"title"`
				Closed bool   `json:"closed"`
			} `json:"nodes"`
		} `json:"projectsV2"`
	} `json:"organization,omitempty"`
	User *struct {
		ProjectsV2 struct {
			Nodes []struct {
				ID     string `json:"id"`
				Number int    `json:"number"`
				Title  string `json:"title"`
				Closed bool   `json:"closed"`
			} `json:"nodes"`
		} `json:"projectsV2"`
	} `json:"user,omitempty"`
}
```

- [ ] **Step 2: Create GraphQL queries**

Create `internal/api/queries.go`:

```go
package api

const queryFetchProject = `query($owner: String!, $number: Int!) {
  organization(login: $owner) {
    projectV2(number: $number) {
      id number title closed
      fields(first: 50) {
        nodes {
          ... on ProjectV2SingleSelectField { id name type options { id name color } }
          ... on ProjectV2IterationField { id name type }
          ... on ProjectV2Field { id name type }
        }
      }
      items(first: 100) {
        nodes {
          id
          ... on ProjectV2Item {
            content {
              ... on Issue {
                number title state url
                assignees(first: 10) { nodes { login } }
                labels(first: 10) { nodes { name } }
              }
              ... on PullRequest {
                number title state url
                assignees(first: 10) { nodes { login } }
                labels(first: 10) { nodes { name } }
              }
            }
            fieldValues(first: 50) {
              nodes {
                ... on ProjectV2ItemFieldSingleSelectValue { field { id name type } name singleSelectOption { id name color } }
                ... on ProjectV2ItemFieldTextValue { field { id name type } text }
                ... on ProjectV2ItemFieldNumberValue { field { id name type } number }
                ... on ProjectV2ItemFieldDateValue { field { id name type } date }
              }
            }
          }
        }
      }
    }
  }
  user(login: $owner) {
    projectV2(number: $number) {
      id number title closed
      fields(first: 50) {
        nodes {
          ... on ProjectV2SingleSelectField { id name type options { id name color } }
          ... on ProjectV2IterationField { id name type }
          ... on ProjectV2Field { id name type }
        }
      }
      items(first: 100) {
        nodes {
          id
          ... on ProjectV2Item {
            content {
              ... on Issue {
                number title state url
                assignees(first: 10) { nodes { login } }
                labels(first: 10) { nodes { name } }
              }
              ... on PullRequest {
                number title state url
                assignees(first: 10) { nodes { login } }
                labels(first: 10) { nodes { name } }
              }
            }
            fieldValues(first: 50) {
              nodes {
                ... on ProjectV2ItemFieldSingleSelectValue { field { id name type } name singleSelectOption { id name color } }
                ... on ProjectV2ItemFieldTextValue { field { id name type } text }
                ... on ProjectV2ItemFieldNumberValue { field { id name type } number }
                ... on ProjectV2ItemFieldDateValue { field { id name type } date }
              }
            }
          }
        }
      }
    }
  }
}`

const queryFetchProjects = `query($owner: String!) {
  organization(login: $owner) {
    projectsV2(first: 50, orderBy: { field: TITLE, direction: ASC }) {
      nodes { id number title closed }
    }
  }
  user(login: $owner) {
    projectsV2(first: 50, orderBy: { field: TITLE, direction: ASC }) {
      nodes { id number title closed }
    }
  }
}`

const mutationMoveItem = `mutation($projectId: ID!, $itemId: ID!, $fieldId: ID!, $optionId: String!) {
  moveProjectV2ItemWithinField(input: {
    projectId: $projectId
    itemId: $itemId
    fieldId: $fieldId
    optionId: $optionId
  }) {
    item { id }
  }
}`

const mutationUpdateItemField = `mutation($projectId: ID!, $itemId: ID!, $fieldId: ID!, $value: String!) {
  updateProjectV2ItemFieldValue(input: {
    projectId: $projectId
    itemId: $itemId
    fieldId: $fieldId
    value: { text: $value }
  }) {
    projectV2Item { id }
  }
}`
```

- [ ] **Step 3: Create API client**

Create `internal/api/client.go`:

```go
package api

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/youruser/gh-projects/internal/model"
)

// Client wraps gh CLI for GraphQL API calls
type Client struct{}

// NewClient creates a new API client
func NewClient() *Client {
	return &Client{}
}

func (c *Client) runGraphQL(query string, variables map[string]interface{}) ([]byte, error) {
	var varArgs []string
	for k, v := range variables {
		jsonVal, err := json.Marshal(v)
		if err != nil {
			return nil, fmt.Errorf("marshal variable %s: %w", k, err)
		}
		varArgs = append(varArgs, fmt.Sprintf("-f %s=%s", k, string(jsonVal)))
	}

	args := append([]string{"api", "graphql", "-f", "query=" + query}, varArgs...)
	cmd := exec.Command("gh", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("gh api graphql: %s: %w", strings.TrimSpace(string(out)), err)
	}
	return out, nil
}

// ProjectListItem is a lightweight project reference for the picker
type ProjectListItem struct {
	ID     string
	Number int
	Title  string
	Closed bool
	Owner  string
	IsOrg  bool
}

// FetchProjects fetches all projects for an owner (org or user)
func (c *Client) FetchProjects(owner string) ([]ProjectListItem, error) {
	out, err := c.runGraphQL(queryFetchProjects, map[string]interface{}{
		"owner": owner,
	})
	if err != nil {
		return nil, err
	}

	var resp ProjectListResponse
	if err := json.Unmarshal(out, &resp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	var items []ProjectListItem
	if resp.Organization != nil {
		for _, p := range resp.Organization.ProjectsV2.Nodes {
			items = append(items, ProjectListItem{
				ID:      p.ID,
				Number:  p.Number,
				Title:   p.Title,
				Closed:  p.Closed,
				Owner:   owner,
				IsOrg:   true,
			})
		}
	}
	if resp.User != nil {
		for _, p := range resp.User.ProjectsV2.Nodes {
			items = append(items, ProjectListItem{
				ID:      p.ID,
				Number:  p.Number,
				Title:   p.Title,
				Closed:  p.Closed,
				Owner:   owner,
				IsOrg:   false,
			})
		}
	}

	return items, nil
}

// FetchProject fetches full project data with fields and items
func (c *Client) FetchProject(owner string, number int) (*model.Project, error) {
	out, err := c.runGraphQL(queryFetchProject, map[string]interface{}{
		"owner":  owner,
		"number": number,
	})
	if err != nil {
		return nil, err
	}

	var resp ProjectV2Response
	if err := json.Unmarshal(out, &resp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	var pNode *ProjectNode
	if resp.Organization != nil {
		pNode = &resp.Organization.ProjectV2
	} else if resp.User != nil {
		pNode = &resp.User.ProjectV2
	} else {
		return nil, fmt.Errorf("project not found")
	}

	return c.parseProject(pNode, owner), nil
}

func (c *Client) parseProject(p *ProjectNode, owner string) *model.Project {
	proj := &model.Project{
		ID:        p.ID,
		Number:    p.Number,
		Title:     p.Title,
		Owner:     owner,
		OwnerType: "user",
		Closed:    p.Closed,
	}

	for _, f := range p.Fields.Nodes {
		field := model.ProjectField{
			ID:   f.ID,
			Name: f.Name,
			Type: model.FieldType(f.Type),
		}
		for _, opt := range f.Options {
			field.Options = append(field.Options, model.FieldOption{
				ID:    opt.ID,
				Name:  opt.Name,
				Color: opt.Color,
			})
		}
		proj.Fields = append(proj.Fields, field)
	}

	for _, item := range p.Items.Nodes {
		pi := model.ProjectItem{
			ID:          item.ID,
			FieldValues: make(map[string]string),
		}

		if item.Content.Issue != nil {
			pi.Number = item.Content.Issue.Number
			pi.Title = item.Content.Issue.Title
			pi.State = item.Content.Issue.State
			pi.URL = item.Content.Issue.URL
			pi.Type = "Issue"
			for _, a := range item.Content.Issue.Assignees.Nodes {
				pi.Assignees = append(pi.Assignees, a.Login)
			}
			for _, l := range item.Content.Issue.Labels.Nodes {
				pi.Labels = append(pi.Labels, l.Name)
			}
		} else if item.Content.PullRequest != nil {
			pi.Number = item.Content.PullRequest.Number
			pi.Title = item.Content.PullRequest.Title
			pi.State = item.Content.PullRequest.State
			pi.URL = item.Content.PullRequest.URL
			pi.Type = "PullRequest"
			for _, a := range item.Content.PullRequest.Assignees.Nodes {
				pi.Assignees = append(pi.Assignees, a.Login)
			}
			for _, l := range item.Content.PullRequest.Labels.Nodes {
				pi.Labels = append(pi.Labels, l.Name)
			}
		}

		for _, fv := range item.FieldValues.Nodes {
			switch {
			case fv.SingleSelectOption.ID != "":
				pi.FieldValues[fv.Field.ID] = fv.SingleSelectOption.ID
			case fv.Text != "":
				pi.FieldValues[fv.Field.ID] = fv.Text
			case fv.Number != nil:
				pi.FieldValues[fv.Field.ID] = fmt.Sprintf("%v", *fv.Number)
			case fv.Date != "":
				pi.FieldValues[fv.Field.ID] = fv.Date
			}
		}

		proj.Items = append(proj.Items, pi)
	}

	return proj
}

// MoveItem moves an item to a new field value
func (c *Client) MoveItem(projectID, itemID, fieldID, optionID string) error {
	_, err := c.runGraphQL(mutationMoveItem, map[string]interface{}{
		"projectId": projectID,
		"itemId":    itemID,
		"fieldId":   fieldID,
		"optionId":  optionID,
	})
	return err
}

// UpdateItemTextField updates a text field value on an item
func (c *Client) UpdateItemTextField(projectID, itemID, fieldID, value string) error {
	_, err := c.runGraphQL(mutationUpdateItemField, map[string]interface{}{
		"projectId": projectID,
		"itemId":    itemID,
		"fieldId":   fieldID,
		"value":     value,
	})
	return err
}
```

- [ ] **Step 4: Verify build**

Run: `go build ./internal/...`
Expected: BUILD SUCCESS

- [ ] **Step 5: Commit**

```bash
git add internal/api/
git commit -m "feat: add API client with GraphQL queries and types"
```

---

## Task 3: Cache Layer (TDD)

**Files:**
- Create: `internal/cache/cache.go`
- Create: `internal/cache/cache_test.go`

- [ ] **Step 1: Write failing tests for cache**

Create `internal/cache/cache_test.go`:

```go
package cache

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/youruser/gh-projects/internal/api"
)

func tempCache(t *testing.T) *Cache {
	t.Helper()
	dir := t.TempDir()
	return &Cache{dir: dir}
}

func TestCacheSetAndGet(t *testing.T) {
	c := tempCache(t)
	resp := &api.ProjectV2Response{}

	err := c.SetProject("testorg", 1, "Test Project", resp)
	if err != nil {
		t.Fatalf("SetProject failed: %v", err)
	}

	got := c.GetProject("testorg", 1)
	if got == nil {
		t.Fatal("GetProject returned nil for cached project")
	}
}

func TestCacheMiss(t *testing.T) {
	c := tempCache(t)

	got := c.GetProject("nonexistent", 999)
	if got != nil {
		t.Error("GetProject should return nil for missing project")
	}
}

func TestCacheStale(t *testing.T) {
	c := tempCache(t)
	resp := &api.ProjectV2Response{}

	// Write index with old timestamp
	indexPath := filepath.Join(c.dir, indexFile)
	entry := IndexEntry{
		Owner:     "testorg",
		Number:    1,
		Title:     "Test",
		FetchedAt: time.Now().Add(-10 * time.Minute), // 10 minutes ago
	}
	data, _ := json.Marshal([]IndexEntry{entry})
	os.WriteFile(indexPath, data, 0644)

	// Write project data
	c.SetProject("testorg", 1, "Test", resp)

	// Should be stale
	got := c.GetProject("testorg", 1)
	if got != nil {
		t.Error("GetProject should return nil for stale project")
	}
}

func TestCacheInvalidate(t *testing.T) {
	c := tempCache(t)
	resp := &api.ProjectV2Response{}

	c.SetProject("testorg", 1, "Test", resp)
	c.Invalidate("testorg", 1)

	got := c.GetProject("testorg", 1)
	if got != nil {
		t.Error("GetProject should return nil after invalidation")
	}
}

func TestCacheCorruptedFile(t *testing.T) {
	c := tempCache(t)

	// Write garbage
	path := filepath.Join(c.dir, "testorg_1.json")
	os.WriteFile(path, []byte("not json"), 0644)

	got := c.GetProject("testorg", 1)
	if got != nil {
		t.Error("GetProject should return nil for corrupted cache")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/cache/ -v`
Expected: FAIL — "undefined: Cache", "undefined: IndexEntry"

- [ ] **Step 3: Implement cache to pass tests**

Create `internal/cache/cache.go`:

```go
package cache

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/youruser/gh-projects/internal/api"
)

const (
	ttlDuration = 5 * time.Minute
	indexFile   = "index.json"
)

// Cache provides persistent disk caching for project data
type Cache struct {
	dir string
}

// New creates a new cache instance
func New(dir string) (*Cache, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create cache dir: %w", err)
	}
	return &Cache{dir: dir}, nil
}

// IndexEntry represents a cached project reference
type IndexEntry struct {
	Owner     string    `json:"owner"`
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	FetchedAt time.Time `json:"fetched_at"`
}

// GetProject returns cached project data if fresh, or nil if stale/missing
func (c *Cache) GetProject(owner string, number int) *api.ProjectV2Response {
	path := c.projectPath(owner, number)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}

	// Check staleness via index
	var entries []IndexEntry
	indexPath := c.indexPath()
	indexData, err := os.ReadFile(indexPath)
	if err == nil {
		json.Unmarshal(indexData, &entries)
		for _, e := range entries {
			if e.Owner == owner && e.Number == number {
				if time.Since(e.FetchedAt) > ttlDuration {
					return nil // stale
				}
			}
		}
	}

	var resp api.ProjectV2Response
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil // corrupted, discard
	}
	return &resp
}

// SetProject stores project data in cache
func (c *Cache) SetProject(owner string, number int, title string, data *api.ProjectV2Response) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshal project: %w", err)
	}

	path := c.projectPath(owner, number)
	if err := os.WriteFile(path, jsonData, 0644); err != nil {
		return fmt.Errorf("write project cache: %w", err)
	}

	return c.updateIndex(IndexEntry{
		Owner:     owner,
		Number:    number,
		Title:     title,
		FetchedAt: time.Now(),
	})
}

// Invalidate removes a cached project
func (c *Cache) Invalidate(owner string, number int) {
	path := c.projectPath(owner, number)
	os.Remove(path)
}

func (c *Cache) projectPath(owner string, number int) string {
	return filepath.Join(c.dir, fmt.Sprintf("%s_%d.json", owner, number))
}

func (c *Cache) indexPath() string {
	return filepath.Join(c.dir, indexFile)
}

func (c *Cache) updateIndex(entry IndexEntry) error {
	indexPath := c.indexPath()
	var entries []IndexEntry

	data, err := os.ReadFile(indexPath)
	if err == nil {
		json.Unmarshal(data, &entries)
	}

	found := false
	for i, e := range entries {
		if e.Owner == entry.Owner && e.Number == entry.Number {
			entries[i] = entry
			found = true
			break
		}
	}
	if !found {
		entries = append(entries, entry)
	}

	jsonData, err := json.Marshal(entries)
	if err != nil {
		return err
	}
	return os.WriteFile(indexPath, jsonData, 0644)
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/cache/ -v`
Expected: PASS — all 5 tests pass

- [ ] **Step 5: Commit**

```bash
git add internal/cache/
git commit -m "feat: add persistent disk cache (TDD)"
```

---

## Task 4: Key Bindings and Styles

**Files:**
- Create: `internal/keys/keys.go`
- Create: `internal/ui/styles.go`

- [ ] **Step 1: Define key bindings**

Create `internal/keys/keys.go`:

```go
package keys

import "github.com/charmbracelet/bubbles/key"

type KeyMap struct {
	Up           key.Binding
	Down         key.Binding
	Left         key.Binding
	Right        key.Binding
	MoveLeft     key.Binding
	MoveRight    key.Binding
	Select       key.Binding
	Edit         key.Binding
	Tab          key.Binding
	SwitchView   key.Binding
	Search       key.Binding
	Sort         key.Binding
	Refresh      key.Binding
	Palette      key.Binding
	Quit         key.Binding
	Escape       key.Binding
	NextProject  key.Binding
	PrevProject  key.Binding
}

var Keys = KeyMap{
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "down"),
	),
	Left: key.NewBinding(
		key.WithKeys("left", "h"),
		key.WithHelp("←/h", "left"),
	),
	Right: key.NewBinding(
		key.WithKeys("right", "l"),
		key.WithHelp("→/l", "right"),
	),
	MoveLeft: key.NewBinding(
		key.WithKeys("shift+left", "shift+h"),
		key.WithHelp("S+←/h", "move item left"),
	),
	MoveRight: key.NewBinding(
		key.WithKeys("shift+right", "shift+l"),
		key.WithHelp("S+→/l", "move item right"),
	),
	Select: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "select"),
	),
	Edit: key.NewBinding(
		key.WithKeys("e"),
		key.WithHelp("e", "edit"),
	),
	Tab: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "next field"),
	),
	SwitchView: key.NewBinding(
		key.WithKeys("v"),
		key.WithHelp("v", "switch view"),
	),
	Search: key.NewBinding(
		key.WithKeys("/"),
		key.WithHelp("/", "search"),
	),
	Sort: key.NewBinding(
		key.WithKeys("s"),
		key.WithHelp("s", "sort"),
	),
	Refresh: key.NewBinding(
		key.WithKeys("R"),
		key.WithHelp("R", "refresh"),
	),
	Palette: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "actions"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q"),
		key.WithHelp("q", "quit"),
	),
	Escape: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "back"),
	),
	NextProject: key.NewBinding(
		key.WithKeys("ctrl+tab"),
		key.WithHelp("Ctrl+Tab", "next project"),
	),
	PrevProject: key.NewBinding(
		key.WithKeys("ctrl+shift+tab"),
		key.WithHelp("Ctrl+Shift+Tab", "prev project"),
	),
}
```

- [ ] **Step 2: Create styles**

Create `internal/ui/styles.go`:

```go
package ui

import "github.com/charmbracelet/lipgloss"

var (
	ColorPrimary    = lipgloss.Color("170")
	ColorMuted      = lipgloss.Color("243")
	ColorSubtle     = lipgloss.Color("240")
	ColorBorder     = lipgloss.Color("238")
	ColorCardBg     = lipgloss.Color("235")
	ColorSelectedBg = lipgloss.Color("57")

	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("15")).
			Padding(0, 1)

	HeaderTabStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243")).
			Padding(0, 1)

	HeaderTabActiveStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("170")).
				Padding(0, 1).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("170"))

	ColumnStyle = lipgloss.NewStyle().
			Padding(0, 1)

	ColumnHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("15")).
				Padding(0, 0).
				MarginBottom(1)

	CardStyle = lipgloss.NewStyle().
			Padding(0, 1).
			MarginBottom(1).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("238"))

	CardSelectedStyle = lipgloss.NewStyle().
				Padding(0, 1).
				MarginBottom(1).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("170"))

	CardNumberStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243"))

	CardTitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("15"))

	CardAssigneeStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("243"))

	TableHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("15")).
				Padding(0, 1).
				Border(lipgloss.NormalBorder(), true, false, true, false).
				BorderForeground(lipgloss.Color("238"))

	TableRowStyle = lipgloss.NewStyle().
			Padding(0, 1)

	TableRowSelectedStyle = lipgloss.NewStyle().
				Padding(0, 1).
				Background(lipgloss.Color("57"))

	StatuslineStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243")).
			Padding(0, 1)

	PaletteStyle = lipgloss.NewStyle().
			Padding(1, 2).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("170")).
			Width(40)

	PaletteKeyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("170"))

	PaletteDescStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("243"))

	ErrorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("1")).
			Bold(true).
			Padding(0, 1)
)
```

- [ ] **Step 3: Verify build**

Run: `go build ./internal/...`
Expected: BUILD SUCCESS

- [ ] **Step 4: Commit**

```bash
git add internal/keys/ internal/ui/styles.go
git commit -m "feat: add key bindings and Lip Gloss styles"
```

---

## Task 5: Project Picker View (TDD)

**Files:**
- Create: `internal/ui/picker.go`
- Create: `internal/ui/picker_test.go`

- [ ] **Step 1: Write failing tests for picker**

Create `internal/ui/picker_test.go`:

```go
package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/youruser/gh-projects/internal/api"
	"github.com/youruser/gh-projects/internal/keys"
)

func TestPickerInitialLoading(t *testing.T) {
	m := newPickerModel()
	if !m.loading {
		t.Error("Picker should start in loading state")
	}
	if m.View() != "\n  Loading projects..." {
		t.Errorf("Loading view mismatch: %q", m.View())
	}
}

func TestPickerShowError(t *testing.T) {
	m := newPickerModel()
	m, _ = m.Update(ProjectsLoadedMsg{Err: fmt.Errorf("auth failed")})
	if m.err == nil {
		t.Error("Picker should store error")
	}
	if m.loading {
		t.Error("Picker should not be loading after error")
	}
}

func TestPickerShowProjects(t *testing.T) {
	m := newPickerModel()
	projects := []api.ProjectListItem{
		{ID: "1", Number: 1, Title: "Project A", Owner: "org"},
		{ID: "2", Number: 2, Title: "Project B", Owner: "org"},
	}
	m, _ = m.Update(ProjectsLoadedMsg{Projects: projects})
	if m.loading {
		t.Error("Picker should not be loading after projects loaded")
	}
	if len(m.filtered) != 2 {
		t.Errorf("Expected 2 filtered projects, got %d", len(m.filtered))
	}
}

func TestPickerNavigation(t *testing.T) {
	m := newPickerModel()
	projects := []api.ProjectListItem{
		{ID: "1", Number: 1, Title: "A", Owner: "org"},
		{ID: "2", Number: 2, Title: "B", Owner: "org"},
	}
	m, _ = m.Update(ProjectsLoadedMsg{Projects: projects})

	// Move down
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m.cursor != 1 {
		t.Errorf("Cursor should be 1 after down, got %d", m.cursor)
	}

	// Move up
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if m.cursor != 0 {
		t.Errorf("Cursor should be 0 after up, got %d", m.cursor)
	}
}

func TestPickerSelect(t *testing.T) {
	m := newPickerModel()
	projects := []api.ProjectListItem{
		{ID: "1", Number: 1, Title: "Test", Owner: "org"},
	}
	m, _ = m.Update(ProjectsLoadedMsg{Projects: projects})

	cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Error("Enter should produce a command")
	}
}

func TestPickerFilter(t *testing.T) {
	m := newPickerModel()
	projects := []api.ProjectListItem{
		{ID: "1", Number: 1, Title: "Alpha", Owner: "org"},
		{ID: "2", Number: 2, Title: "Beta", Owner: "org"},
		{ID: "3", Number: 3, Title: "Alpha Beta", Owner: "org"},
	}
	m, _ = m.Update(ProjectsLoadedMsg{Projects: projects})

	// Type 'a' to filter
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	if len(m.filtered) != 2 {
		t.Errorf("Expected 2 filtered results for 'a', got %d", len(m.filtered))
	}

	// Type 'l' to narrow
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	if len(m.filtered) != 2 {
		t.Errorf("Expected 2 filtered results for 'al', got %d", len(m.filtered))
	}
}

func TestPickerQuit(t *testing.T) {
	m := newPickerModel()
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Error("q should produce quit command")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/ui/ -v -run TestPicker`
Expected: FAIL — "undefined: pickerModel", "undefined: ProjectsLoadedMsg"

- [ ] **Step 3: Implement picker to pass tests**

Create `internal/ui/picker.go`:

```go
package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/youruser/gh-projects/internal/api"
	"github.com/youruser/gh-projects/internal/keys"
)

// ProjectSelectedMsg is sent when a project is selected
type ProjectSelectedMsg struct {
	Owner  string
	Number int
	Title  string
	IsOrg  bool
}

// ProjectsLoadedMsg carries fetched project list
type ProjectsLoadedMsg struct {
	Projects []api.ProjectListItem
	Err      error
}

type pickerModel struct {
	projects []api.ProjectListItem
	cursor   int
	filter   string
	filtered []int
	err      error
	loading  bool
	width    int
	height   int
}

func newPickerModel() pickerModel {
	return pickerModel{
		loading:  true,
		filtered: []int{},
	}
}

func (m pickerModel) Init() tea.Cmd {
	return nil
}

func (m pickerModel) Update(msg tea.Msg) (pickerModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case ProjectsLoadedMsg:
		m.loading = false
		if msg.Err != nil {
			m.err = msg.Err
			return m, nil
		}
		m.projects = msg.Projects
		m.rebuildFilter()
		return m, nil

	case tea.KeyMsg:
		if key.Matches(msg, keys.Keys.Quit) {
			return m, tea.Quit
		}

		if m.loading || m.err != nil {
			return m, nil
		}

		switch {
		case key.Matches(msg, keys.Keys.Up):
			if m.cursor > 0 {
				m.cursor--
			}
		case key.Matches(msg, keys.Keys.Down):
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
			}
		case key.Matches(msg, keys.Keys.Select):
			if len(m.filtered) > 0 {
				idx := m.filtered[m.cursor]
				p := m.projects[idx]
				return m, func() tea.Msg {
					return ProjectSelectedMsg{
						Owner:  p.Owner,
						Number: p.Number,
						Title:  p.Title,
						IsOrg:  p.IsOrg,
					}
				}
			}
		default:
			if msg.Type == tea.KeyRunes {
				m.filter += string(msg.Runes)
				m.rebuildFilter()
				m.cursor = 0
			}
			if msg.Type == tea.KeyBackspace && len(m.filter) > 0 {
				m.filter = m.filter[:len(m.filter)-1]
				m.rebuildFilter()
				m.cursor = 0
			}
		}
	}

	return m, nil
}

func (m *pickerModel) rebuildFilter() {
	m.filtered = nil
	for i, p := range m.projects {
		if m.filter == "" || strings.Contains(strings.ToLower(p.Title), strings.ToLower(m.filter)) {
			m.filtered = append(m.filtered, i)
		}
	}
}

func (m pickerModel) View() string {
	if m.loading {
		return "\n  Loading projects..."
	}

	if m.err != nil {
		return fmt.Sprintf("\n  Error: %v\n\n  Make sure you're authenticated: gh auth login", m.err)
	}

	if len(m.projects) == 0 {
		return "\n  No projects found.\n\n  Create one at https://github.com"
	}

	var b []string
	b = append(b, "")
	b = append(b, "  Select a project")
	b = append(b, "")

	if m.filter != "" {
		b = append(b, fmt.Sprintf("  Filter: %s_", m.filter))
		b = append(b, "")
	}

	for _, idx := range m.filtered {
		p := m.projects[idx]
		cursor := "  "
		if idx == m.filtered[m.cursor] {
			cursor = " >"
		}

		title := p.Title
		if len(title) > 30 {
			title = title[:27] + "..."
		}

		numberStr := fmt.Sprintf("#%d", p.Number)
		line := fmt.Sprintf("%s %-30s %8s", cursor, title, numberStr)
		if idx == m.filtered[m.cursor] {
			line = CardSelectedStyle.Render(line)
		}
		b = append(b, line)
	}

	b = append(b, "")
	b = append(b, StatuslineStyle.Render("  ↑/↓ navigate  enter select  / filter  q quit"))

	return lipgloss.JoinVertical(lipgloss.Left, b...)
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/ui/ -v -run TestPicker`
Expected: PASS — all 6 tests pass

- [ ] **Step 5: Commit**

```bash
git add internal/ui/picker.go internal/ui/picker_test.go
git commit -m "feat: add interactive project picker view (TDD)"
```

---

## Task 6: Header and Statusline (TDD)

**Files:**
- Create: `internal/ui/header.go`
- Create: `internal/ui/header_test.go`
- Create: `internal/ui/statusline.go`
- Create: `internal/ui/statusline_test.go`

- [ ] **Step 1: Write failing tests for header**

Create `internal/ui/header_test.go`:

```go
package ui

import (
	"strings"
	"testing"

	"github.com/youruser/gh-projects/internal/model"
)

func TestHeaderEmpty(t *testing.T) {
	m := newHeaderModel()
	if m.View() != "" {
		t.Error("Empty header should return empty string")
	}
}

func TestHeaderBoardView(t *testing.T) {
	m := newHeaderModel()
	m.projectTitle = "My Project"
	m.viewMode = model.BoardView
	m.width = 80

	view := m.View()
	if !strings.Contains(view, "My Project") {
		t.Error("Header should contain project title")
	}
	if !strings.Contains(view, "Board") {
		t.Error("Header should contain Board tab")
	}
}

func TestHeaderViewSwitch(t *testing.T) {
	m := newHeaderModel()
	m.projectTitle = "Test"
	m.viewMode = model.TableView
	m.width = 80

	view := m.View()
	if !strings.Contains(view, "Table") {
		t.Error("Header should show Table as active")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/ui/ -v -run TestHeader`
Expected: FAIL — "undefined: headerModel"

- [ ] **Step 3: Implement header to pass tests**

Create `internal/ui/header.go`:

```go
package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/youruser/gh-projects/internal/model"
)

type headerModel struct {
	projectTitle string
	viewMode     model.ViewMode
	width        int
}

func newHeaderModel() headerModel {
	return headerModel{}
}

func (m headerModel) Update(msg tea.Msg) (headerModel, tea.Cmd) {
	return m, nil
}

func (m headerModel) View() string {
	if m.projectTitle == "" {
		return ""
	}

	title := HeaderStyle.Render(m.projectTitle)

	boardTab := HeaderTabStyle.Render("Board")
	tableTab := HeaderTabStyle.Render("Table")
	if m.viewMode == model.BoardView {
		boardTab = HeaderTabActiveStyle.Render("Board")
	} else {
		tableTab = HeaderTabActiveStyle.Render("Table")
	}

	tabs := fmt.Sprintf("%s %s", boardTab, tableTab)
	help := StatuslineStyle.Render("? help")

	gap := m.width - lipgloss.Width(title) - lipgloss.Width(tabs) - lipgloss.Width(help) - 4
	if gap < 0 {
		gap = 0
	}

	return lipgloss.JoinHorizontal(
		lipgloss.Center,
		title,
		strings.Repeat(" ", 2),
		tabs,
		strings.Repeat(" ", gap),
		help,
	)
}
```

- [ ] **Step 4: Run header tests to verify they pass**

Run: `go test ./internal/ui/ -v -run TestHeader`
Expected: PASS

- [ ] **Step 5: Write failing tests for statusline**

Create `internal/ui/statusline_test.go`:

```go
package ui

import (
	"strings"
	"testing"
)

func TestStatuslineEmpty(t *testing.T) {
	m := newStatuslineModel()
	m.width = 80
	view := m.View()
	if strings.TrimSpace(view) == "" {
		t.Error("Statusline should not be empty")
	}
}

func TestStatuslineError(t *testing.T) {
	m := newStatuslineModel()
	m.width = 80
	m, _ = m.showError("something broke")
	if m.errMsg != "something broke" {
		t.Errorf("Error message not set: got %q", m.errMsg)
	}
	if m.errTimer <= 0 {
		t.Error("Error timer should be positive")
	}
}
```

- [ ] **Step 6: Run tests to verify they fail**

Run: `go test ./internal/ui/ -v -run TestStatusline`
Expected: FAIL — "undefined: statuslineModel"

- [ ] **Step 7: Implement statusline to pass tests**

Create `internal/ui/statusline.go`:

```go
package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type statuslineModel struct {
	leftText  string
	rightText string
	width     int
	errMsg    string
	errTimer  int
}

func newStatuslineModel() statuslineModel {
	return statuslineModel{}
}

func (m statuslineModel) Update(msg tea.Msg) (statuslineModel, tea.Cmd) {
	return m, nil
}

func (m statuslineModel) showError(msg string) (statuslineModel, tea.Cmd) {
	m.errMsg = msg
	m.errTimer = 180
	return m, nil
}

type errorTickMsg struct{}

func (m statuslineModel) View() string {
	left := StatuslineStyle.Render(m.leftText)
	right := StatuslineStyle.Render(m.rightText)

	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right) - 2
	if gap < 0 {
		gap = 0
	}

	line := left + strings.Repeat(" ", gap) + right

	if m.errMsg != "" && m.errTimer > 0 {
		line += "\n" + ErrorStyle.Render("  "+m.errMsg)
	}

	return line
}
```

- [ ] **Step 8: Run all tests to verify they pass**

Run: `go test ./internal/ui/ -v`
Expected: PASS

- [ ] **Step 9: Commit**

```bash
git add internal/ui/header.go internal/ui/header_test.go internal/ui/statusline.go internal/ui/statusline_test.go
git commit -m "feat: add header and statusline models (TDD)"
```

---

## Task 7: Board View (TDD)

**Files:**
- Create: `internal/ui/board.go`
- Create: `internal/ui/board_test.go`

- [ ] **Step 1: Write failing tests for board**

Create `internal/ui/board_test.go`:

```go
package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/youruser/gh-projects/internal/model"
)

func testProject() *model.Project {
	return &model.Project{
		ID:     "proj1",
		Title:  "Test Project",
		Fields: []model.ProjectField{
			{
				ID:   "f1",
				Name: "Status",
				Type: model.FieldSingleSelect,
				Options: []model.FieldOption{
					{ID: "opt1", Name: "Todo"},
					{ID: "opt2", Name: "Done"},
				},
			},
		},
		Items: []model.ProjectItem{
			{ID: "i1", Number: 1, Title: "Task 1", FieldValues: map[string]string{"f1": "opt1"}},
			{ID: "i2", Number: 2, Title: "Task 2", FieldValues: map[string]string{"f1": "opt2"}},
		},
	}
}

func TestBoardRendersColumns(t *testing.T) {
	m := newBoardModel(testProject())
	m.width = 80
	m.height = 24

	view := m.View()
	if !strings.Contains(view, "Todo") {
		t.Error("Board should render Todo column")
	}
	if !strings.Contains(view, "Done") {
		t.Error("Board should render Done column")
	}
}

func TestBoardNavigation(t *testing.T) {
	m := newBoardModel(testProject())
	m.width = 80
	m.height = 24

	// Move right to second column
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	if m.activeCol != 1 {
		t.Errorf("Expected activeCol 1, got %d", m.activeCol)
	}

	// Move left back
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	if m.activeCol != 0 {
		t.Errorf("Expected activeCol 0, got %d", m.activeCol)
	}
}

func TestBoardNoSingleSelectField(t *testing.T) {
	proj := &model.Project{
		Fields: []model.ProjectField{
			{ID: "f1", Name: "Title", Type: model.FieldText},
		},
	}
	m := newBoardModel(proj)
	view := m.View()
	if !strings.Contains(view, "No single-select field") {
		t.Error("Should show error when no single-select field")
	}
}

func TestBoardMoveCard(t *testing.T) {
	m := newBoardModel(testProject())
	m.width = 80
	m.height = 24

	// Move card right (Shift+Right)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}, Modifiers: tea.ModShift})
	if cmd == nil {
		t.Error("Move card should produce a command")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/ui/ -v -run TestBoard`
Expected: FAIL — "undefined: boardModel"

- [ ] **Step 3: Implement board to pass tests**

Create `internal/ui/board.go`:

```go
package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/youruser/gh-projects/internal/api"
	"github.com/youruser/gh-projects/internal/keys"
	"github.com/youruser/gh-projects/internal/model"
)

type boardModel struct {
	project     *model.Project
	columnField *model.ProjectField
	columns     []boardColumn
	activeCol   int
	activeCard  int
	width       int
	height      int
}

type boardColumn struct {
	option model.FieldOption
	items  []model.ProjectItem
}

func newBoardModel(proj *model.Project) boardModel {
	m := boardModel{project: proj}

	for i, f := range proj.Fields {
		if f.Type == model.FieldSingleSelect {
			m.columnField = &proj.Fields[i]
			break
		}
	}

	if m.columnField != nil {
		m.buildColumns()
	}

	return m
}

func (m *boardModel) buildColumns() {
	groups := m.project.ItemsByFieldGroups(m.columnField.ID)
	m.columns = nil
	for _, opt := range m.columnField.Options {
		items := groups[opt.Name]
		if items == nil {
			items = []model.ProjectItem{}
		}
		m.columns = append(m.columns, boardColumn{option: opt, items: items})
	}
}

func (m boardModel) Init() tea.Cmd { return nil }

func (m boardModel) Update(msg tea.Msg) (boardModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		if m.columnField == nil {
			return m, nil
		}

		switch {
		case key.Matches(msg, keys.Keys.Left):
			if m.activeCol > 0 {
				m.activeCol--
				m.clampCard()
			}
		case key.Matches(msg, keys.Keys.Right):
			if m.activeCol < len(m.columns)-1 {
				m.activeCol++
				m.clampCard()
			}
		case key.Matches(msg, keys.Keys.Up):
			if m.activeCard > 0 {
				m.activeCard--
			}
		case key.Matches(msg, keys.Keys.Down):
			if m.activeCard < len(m.columns[m.activeCol].items)-1 {
				m.activeCard++
			}
		case key.Matches(msg, keys.Keys.MoveRight):
			return m.moveCard(1)
		case key.Matches(msg, keys.Keys.MoveLeft):
			return m.moveCard(-1)
		case key.Matches(msg, keys.Keys.SwitchView):
			return m, switchViewCmd(model.TableView)
		}
	}

	return m, nil
}

func (m *boardModel) clampCard() {
	if len(m.columns) == 0 {
		return
	}
	col := m.columns[m.activeCol]
	if m.activeCard >= len(col.items) {
		m.activeCard = len(col.items) - 1
	}
	if m.activeCard < 0 {
		m.activeCard = 0
	}
}

func (m boardModel) moveCard(direction int) (boardModel, tea.Cmd) {
	newCol := m.activeCol + direction
	if newCol < 0 || newCol >= len(m.columns) {
		return m, nil
	}
	if len(m.columns[m.activeCol].items) == 0 {
		return m, nil
	}

	item := m.columns[m.activeCol].items[m.activeCard]
	targetOption := m.columns[newCol].option

	m.columns[m.activeCol].items = append(
		m.columns[m.activeCol].items[:m.activeCard],
		m.columns[m.activeCol].items[m.activeCard+1:]...,
	)
	m.columns[newCol].items = append(m.columns[newCol].items, item)
	m.clampCard()

	return m, moveItemCmd(m.project.ID, item.ID, m.columnField.ID, targetOption.ID)
}

func (m boardModel) View() string {
	if m.columnField == nil {
		return "\n  No single-select field found. Cannot display board view."
	}

	if len(m.columns) == 0 {
		return "\n  No items in this project."
	}

	colWidth := 24
	numCols := len(m.columns)
	totalNeeded := numCols * (colWidth + 2)
	if totalNeeded > m.width && m.width > 0 {
		colWidth = (m.width / numCols) - 4
		if colWidth < 16 {
			colWidth = 16
		}
	}

	var columns []string
	for i, col := range m.columns {
		columns = append(columns, m.renderColumn(col, i, colWidth))
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, columns...)
}

func (m boardModel) renderColumn(col boardColumn, idx int, width int) string {
	var b []string

	header := ColumnHeaderStyle.Render(fmt.Sprintf("%s (%d)", col.option.Name, len(col.items)))
	b = append(b, header)
	b = append(b, "")

	for j, item := range col.items {
		card := m.renderCard(item, width)
		if idx == m.activeCol && j == m.activeCard {
			card = CardSelectedStyle.Width(width).Render(card)
		} else {
			card = CardStyle.Width(width).Render(card)
		}
		b = append(b, card)
	}

	return ColumnStyle.Render(lipgloss.JoinVertical(lipgloss.Left, b...))
}

func (m boardModel) renderCard(item model.ProjectItem, width int) string {
	number := CardNumberStyle.Render(fmt.Sprintf("#%d", item.Number))
	title := CardTitleStyle.Render(truncate(item.Title, width-8))

	var lines []string
	lines = append(lines, fmt.Sprintf("%s %s", number, title))

	if len(item.Assignees) > 0 {
		assignee := CardAssigneeStyle.Render("@" + item.Assignees[0])
		lines = append(lines, assignee)
	}

	return strings.Join(lines, "\n")
}

func truncate(s string, max int) string {
	if max < 3 {
		max = 3
	}
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func moveItemCmd(projectID, itemID, fieldID, optionID string) tea.Cmd {
	return func() tea.Msg {
		client := api.NewClient()
		err := client.MoveItem(projectID, itemID, fieldID, optionID)
		if err != nil {
			return moveItemErrMsg{err: err}
		}
		return moveItemOKMsg{}
	}
}

type moveItemOKMsg struct{}
type moveItemErrMsg struct{ err error }

func switchViewCmd(mode model.ViewMode) tea.Cmd {
	return func() tea.Msg {
		return switchViewMsg{mode: mode}
	}
}

type switchViewMsg struct{ mode model.ViewMode }
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/ui/ -v -run TestBoard`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/ui/board.go internal/ui/board_test.go
git commit -m "feat: add kanban board view with card movement (TDD)"
```

---

## Task 8: Table View (TDD)

**Files:**
- Create: `internal/ui/table.go`
- Create: `internal/ui/table_test.go`

- [ ] **Step 1: Write failing tests for table**

Create `internal/ui/table_test.go`:

```go
package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/youruser/gh-projects/internal/model"
)

func TestTableRendersHeaders(t *testing.T) {
	m := newTableModel(testProject())
	m.width = 80
	m.height = 24

	view := m.View()
	if !strings.Contains(view, "Status") {
		t.Error("Table should render Status column header")
	}
}

func TestTableRendersItems(t *testing.T) {
	m := newTableModel(testProject())
	m.width = 80
	m.height = 24

	view := m.View()
	if !strings.Contains(view, "#1") {
		t.Error("Table should render item #1")
	}
	if !strings.Contains(view, "Task 1") {
		t.Error("Table should render item title")
	}
}

func TestTableNavigation(t *testing.T) {
	m := newTableModel(testProject())
	m.width = 80
	m.height = 24

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m.cursor != 1 {
		t.Errorf("Expected cursor 1, got %d", m.cursor)
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if m.cursor != 0 {
		t.Errorf("Expected cursor 0, got %d", m.cursor)
	}
}

func TestTableSort(t *testing.T) {
	m := newTableModel(testProject())
	m.width = 80
	m.height = 24

	// Press 's' to sort
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	if !m.sortAsc && m.sortCol == 0 {
		t.Error("Sort should toggle ascending")
	}
}

func TestTableEmpty(t *testing.T) {
	proj := &model.Project{
		Fields: []model.ProjectField{},
		Items:  []model.ProjectItem{},
	}
	m := newTableModel(proj)
	view := m.View()
	if !strings.Contains(view, "No items") {
		t.Error("Empty table should show 'No items'")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/ui/ -v -run TestTable`
Expected: FAIL — "undefined: tableModel"

- [ ] **Step 3: Implement table to pass tests**

Create `internal/ui/table.go`:

```go
package ui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/youruser/gh-projects/internal/keys"
	"github.com/youruser/gh-projects/internal/model"
)

type tableModel struct {
	project *model.Project
	columns []tableColumn
	cursor  int
	sortCol int
	sortAsc bool
	width   int
	height  int
}

type tableColumn struct {
	field model.ProjectField
}

func newTableModel(proj *model.Project) tableModel {
	m := tableModel{project: proj, sortCol: 0, sortAsc: true}

	for _, f := range proj.Fields {
		m.columns = append(m.columns, tableColumn{field: f})
	}

	return m
}

func (m tableModel) Init() tea.Cmd { return nil }

func (m tableModel) Update(msg tea.Msg) (tableModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Keys.Up):
			if m.cursor > 0 {
				m.cursor--
			}
		case key.Matches(msg, keys.Keys.Down):
			if m.cursor < len(m.project.Items)-1 {
				m.cursor++
			}
		case key.Matches(msg, keys.Keys.Left):
			if m.sortCol > 0 {
				m.sortCol--
			}
		case key.Matches(msg, keys.Keys.Right):
			if m.sortCol < len(m.columns)-1 {
				m.sortCol++
			}
		case key.Matches(msg, keys.Keys.Sort):
			if m.sortCol == m.sortCol {
				m.sortAsc = !m.sortAsc
			} else {
				m.sortCol = m.sortCol
				m.sortAsc = true
			}
			m.sortItems()
		case key.Matches(msg, keys.Keys.SwitchView):
			return m, switchViewCmd(model.BoardView)
		}
	}

	return m, nil
}

func (m *tableModel) sortItems() {
	if m.sortCol >= len(m.columns) {
		return
	}
	field := m.columns[m.sortCol].field

	sort.SliceStable(m.project.Items, func(i, j int) bool {
		vi := m.project.Items[i].FieldValues[field.ID]
		vj := m.project.Items[j].FieldValues[field.ID]
		if m.sortAsc {
			return vi < vj
		}
		return vi > vj
	})
}

func (m tableModel) View() string {
	if len(m.columns) == 0 || len(m.project.Items) == 0 {
		return "\n  No items to display."
	}

	colWidths := make([]int, len(m.columns))
	availableWidth := m.width - 4
	if availableWidth < 40 {
		availableWidth = 80
	}

	colWidths[0] = 6
	remaining := availableWidth - colWidths[0]

	for i := 1; i < len(m.columns); i++ {
		w := remaining / len(m.columns)
		if w < 12 {
			w = 12
		}
		colWidths[i] = w
	}

	var headerCells []string
	for i, col := range m.columns {
		label := col.field.Name
		if i == m.sortCol {
			if m.sortAsc {
				label += " ▲"
			} else {
				label += " ▼"
			}
		}
		cell := truncateCell(label, colWidths[i])
		headerCells = append(headerCells, cell)
	}
	header := TableHeaderStyle.Render(strings.Join(headerCells, ""))

	var rows []string
	for i, item := range m.project.Items {
		var cells []string
		for j, col := range m.columns {
			var val string
			if j == 0 {
				val = fmt.Sprintf("#%d", item.Number)
			} else {
				val = m.resolveFieldValue(item, col.field)
			}
			cell := truncateCell(val, colWidths[j])
			cells = append(cells, cell)
		}
		row := strings.Join(cells, "")
		if i == m.cursor {
			row = TableRowSelectedStyle.Render(row)
		} else {
			row = TableRowStyle.Render(row)
		}
		rows = append(rows, row)
	}

	content := header + "\n" + strings.Join(rows, "\n")
	help := StatuslineStyle.Render("  ↑/↓ row  ←/→ col  s sort  v board  / search")

	return content + "\n\n" + help
}

func (m tableModel) resolveFieldValue(item model.ProjectItem, field model.ProjectField) string {
	val, ok := item.FieldValues[field.ID]
	if !ok {
		return ""
	}

	if field.Type == model.FieldSingleSelect {
		for _, opt := range field.Options {
			if opt.ID == val {
				return opt.Name
			}
		}
	}

	return val
}

func truncateCell(s string, width int) string {
	if width < 1 {
		return ""
	}
	if len(s) > width {
		return s[:width-1] + "…"
	}
	return s + strings.Repeat(" ", width-len(s))
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/ui/ -v -run TestTable`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/ui/table.go internal/ui/table_test.go
git commit -m "feat: add table (spreadsheet) view (TDD)"
```

---

## Task 9: Action Palette (TDD)

**Files:**
- Create: `internal/ui/palette.go`
- Create: `internal/ui/palette_test.go`

- [ ] **Step 1: Write failing tests for palette**

Create `internal/ui/palette_test.go`:

```go
package ui

import (
	"strings"
	"testing"
)

func TestPaletteHiddenByDefault(t *testing.T) {
	m := newPaletteModel()
	if m.visible {
		t.Error("Palette should be hidden by default")
	}
	if m.View() != "" {
		t.Error("Hidden palette should return empty string")
	}
}

func TestPaletteToggle(t *testing.T) {
	m := newPaletteModel()
	m.toggle("board")
	if !m.visible {
		t.Error("Palette should be visible after toggle")
	}
	if len(m.actions) == 0 {
		t.Error("Palette should have actions")
	}
}

func TestPaletteShowsBoardActions(t *testing.T) {
	m := newPaletteModel()
	m.toggle("board")

	view := m.View()
	if !strings.Contains(view, "move card") {
		t.Error("Board palette should show 'move card' action")
	}
}

func TestPaletteShowsTableActions(t *testing.T) {
	m := newPaletteModel()
	m.toggle("table")

	view := m.View()
	if !strings.Contains(view, "sort column") {
		t.Error("Table palette should show 'sort column' action")
	}
}

func TestPaletteClose(t *testing.T) {
	m := newPaletteModel()
	m.toggle("board")
	m.toggle("board")
	if m.visible {
		t.Error("Palette should close on second toggle")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/ui/ -v -run TestPalette`
Expected: FAIL — "undefined: paletteModel"

- [ ] **Step 3: Implement palette to pass tests**

Create `internal/ui/palette.go`:

```go
package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type paletteAction struct {
	key  string
	desc string
}

type paletteModel struct {
	visible bool
	actions []paletteAction
	width   int
}

func newPaletteModel() paletteModel {
	return paletteModel{}
}

func (m *paletteModel) toggle(viewName string) {
	m.visible = !m.visible
	if m.visible {
		m.actions = m.defaultActions(viewName)
	}
}

func (m paletteModel) defaultActions(viewName string) []paletteAction {
	common := []paletteAction{
		{"↑/↓", "navigate"},
		{"v", "switch view"},
		{"R", "refresh"},
		{"/", "search"},
		{"?", "close"},
		{"q", "quit"},
	}

	switch viewName {
	case "board":
		return append([]paletteAction{
			{"←/→", "switch columns"},
			{"S+←→", "move card"},
			{"e", "edit field"},
		}, common...)
	case "table":
		return append([]paletteAction{
			{"←/→", "switch columns"},
			{"s", "sort column"},
			{"e", "edit cell"},
		}, common...)
	case "picker":
		return []paletteAction{
			{"↑/↓", "navigate"},
			{"/", "filter"},
			{"enter", "select"},
			{"q", "quit"},
		}
	default:
		return common
	}
}

func (m paletteModel) Update(msg tea.Msg) (paletteModel, tea.Cmd) {
	return m, nil
}

func (m paletteModel) View() string {
	if !m.visible {
		return ""
	}

	var lines []string
	lines = append(lines, PaletteKeyStyle.Render(" Actions"))
	lines = append(lines, "")

	for _, a := range m.actions {
		line := fmt.Sprintf("  %-12s %s",
			PaletteKeyStyle.Render(a.key),
			PaletteDescStyle.Render(a.desc),
		)
		lines = append(lines, line)
	}

	content := strings.Join(lines, "\n")
	return PaletteStyle.Render(content)
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/ui/ -v -run TestPalette`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/ui/palette.go internal/ui/palette_test.go
git commit -m "feat: add action palette overlay (TDD)"
```

---

## Task 10: Root Model and Main Entry Point

**Files:**
- Create: `internal/ui/root.go`
- Create: `internal/ui/root_test.go`
- Modify: `cmd/main.go`

- [ ] **Step 1: Write failing tests for root**

Create `internal/ui/root_test.go`:

```go
package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/youruser/gh-projects/internal/model"
)

func TestRootStartsInPickerState(t *testing.T) {
	m := NewRootModel()
	if m.state != statePicker {
		t.Error("Root should start in picker state")
	}
}

func TestRootWindowSize(t *testing.T) {
	m := NewRootModel()
	m, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	if m.width != 120 {
		t.Errorf("Width should be 120, got %d", m.width)
	}
	if m.height != 40 {
		t.Errorf("Height should be 40, got %d", m.height)
	}
}

func TestRootSwitchView(t *testing.T) {
	m := NewRootModel()
	m, _ = m.Update(switchViewMsg{mode: model.TableView})
	if m.state != stateTable {
		t.Error("Should switch to table state")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/ui/ -v -run TestRoot`
Expected: FAIL — "undefined: NewRootModel"

- [ ] **Step 3: Implement root model to pass tests**

Create `internal/ui/root.go`:

```go
package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/youruser/gh-projects/internal/api"
	"github.com/youruser/gh-projects/internal/cache"
	"github.com/youruser/gh-projects/internal/keys"
	"github.com/youruser/gh-projects/internal/model"
)

type viewState int

const (
	statePicker viewState = iota
	stateBoard
	stateTable
)

type rootModel struct {
	state      viewState
	picker     pickerModel
	header     headerModel
	board      boardModel
	table      tableModel
	statusline statuslineModel
	palette    paletteModel
	session    model.Session
	cache      *cache.Cache
	client     *api.Client
	width      int
	height     int
}

func NewRootModel() rootModel {
	c, _ := cache.New("/tmp/gh-projects-test")
	return rootModel{
		state:      statePicker,
		picker:     newPickerModel(),
		header:     newHeaderModel(),
		statusline: newStatuslineModel(),
		palette:    newPaletteModel(),
		cache:      c,
		client:     api.NewClient(),
	}
}

func (m rootModel) Init() tea.Cmd {
	return tea.Batch(
		m.fetchProjects(),
		tea.EnterAltScreen,
	)
}

func (m rootModel) fetchProjects() tea.Cmd {
	return func() tea.Msg {
		cmd := api.NewClient()
		projects, err := cmd.FetchProjects("me")
		if err != nil {
			return ProjectsLoadedMsg{Err: err}
		}
		return ProjectsLoadedMsg{Projects: projects}
	}
}

func (m rootModel) Update(msg tea.Msg) (rootModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.header.width = msg.Width
		m.statusline.width = msg.Width
		return m, nil

	case ProjectSelectedMsg:
		return m.loadProject(msg)

	case ProjectsLoadedMsg:
		var cmd tea.Cmd
		m.picker, cmd = m.picker.Update(msg)
		cmds = append(cmds, cmd)

	case switchViewMsg:
		if msg.mode == model.BoardView {
			m.state = stateBoard
			m.header.viewMode = model.BoardView
		} else {
			m.state = stateTable
			m.header.viewMode = model.TableView
		}

	case tea.KeyMsg:
		if key.Matches(msg, keys.Keys.Palette) {
			viewName := m.currentViewName()
			m.palette.toggle(viewName)
			return m, nil
		}

		if key.Matches(msg, keys.Keys.Escape) {
			if m.palette.visible {
				m.palette.visible = false
				return m, nil
			}
		}

		if m.palette.visible {
			return m, nil
		}

		if key.Matches(msg, keys.Keys.NextProject) {
			m.session.NextProject()
			return m, m.loadActiveProject()
		}
		if key.Matches(msg, keys.Keys.PrevProject) {
			m.session.PrevProject()
			return m, m.loadActiveProject()
		}

	case moveItemErrMsg:
		m.statusline, _ = m.statusline.showError(fmt.Sprintf("Failed to move item: %v", msg.err))
	}

	switch m.state {
	case statePicker:
		var cmd tea.Cmd
		m.picker, cmd = m.picker.Update(msg)
		cmds = append(cmds, cmd)
	case stateBoard:
		var cmd tea.Cmd
		m.board, cmd = m.board.Update(msg)
		cmds = append(cmds, cmd)
	case stateTable:
		var cmd tea.Cmd
		m.table, cmd = m.table.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m *rootModel) loadProject(msg ProjectSelectedMsg) (rootModel, tea.Cmd) {
	m.state = stateBoard
	m.header.projectTitle = msg.Title
	m.header.viewMode = model.BoardView
	m.palette.visible = false

	return m, func() tea.Msg {
		proj, err := m.client.FetchProject(msg.Owner, msg.Number)
		if err != nil {
			return projectLoadedMsg{err: err}
		}
		m.session.AddProject(&model.LoadedProject{
			Project:  proj,
			ViewMode: model.BoardView,
		})
		return projectLoadedMsg{project: proj}
	}
}

type projectLoadedMsg struct {
	project *model.Project
	err     error
}

func (m rootModel) loadActiveProject() tea.Cmd {
	active := m.session.Active()
	if active == nil {
		m.state = statePicker
		return nil
	}
	m.header.projectTitle = active.Project.Title
	m.header.viewMode = active.ViewMode

	switch active.ViewMode {
	case model.BoardView:
		m.state = stateBoard
		m.board = newBoardModel(active.Project)
		m.board.width = m.width
		m.board.height = m.height
	case model.TableView:
		m.state = stateTable
		m.table = newTableModel(active.Project)
		m.table.width = m.width
		m.table.height = m.height
	}
	return nil
}

func (m rootModel) currentViewName() string {
	switch m.state {
	case statePicker:
		return "picker"
	case stateBoard:
		return "board"
	case stateTable:
		return "table"
	default:
		return "unknown"
	}
}

func (m rootModel) View() string {
	var content string

	switch m.state {
	case statePicker:
		content = m.picker.View()
	case stateBoard:
		content = m.board.View()
	case stateTable:
		content = m.table.View()
	}

	header := m.header.View()
	statusline := m.statusline.View()

	contentHeight := m.height - 3
	if contentHeight < 1 {
		contentHeight = 1
	}

	var mainArea string
	if lipgloss.Height(content) > contentHeight {
		lines := strings.Split(content, "\n")
		if len(lines) > contentHeight {
			lines = lines[len(lines)-contentHeight:]
		}
		mainArea = strings.Join(lines, "\n")
	} else {
		mainArea = content
	}

	palette := m.palette.View()
	if palette != "" {
		mainArea = mainArea + "\n" + palette
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		mainArea,
		statusline,
	)
}
```

- [ ] **Step 4: Update main entry point**

Modify `cmd/main.go`:

```go
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/youruser/gh-projects/internal/ui"
)

func main() {
	p := tea.NewProgram(ui.NewRootModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
```

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test ./internal/ui/ -v -run TestRoot`
Expected: PASS

- [ ] **Step 6: Verify build**

Run: `go build ./cmd/`
Expected: BUILD SUCCESS

- [ ] **Step 7: Commit**

```bash
git add cmd/main.go internal/ui/root.go internal/ui/root_test.go
git commit -m "feat: add root model and wire up TUI entry point"
```

---

## Task 11: TUI Integration Tests with tuistory

**Files:**
- Create: `test/tui_test.go` (tuistory integration tests)

**Prerequisites:** `tuistory` CLI installed via Bun, `bun --version` returns ok.

- [ ] **Step 1: Verify tuistory is available**

```bash
which tuistory && tuistory --help
```

Expected: tuistory help output. If missing, install:
```bash
bun install -g tuistory
```

- [ ] **Step 2: Build the binary**

```bash
go build -o ./gh-projects ./cmd/
```

Expected: Binary `gh-projects` created

- [ ] **Step 3: Write tuistory integration test**

Create `test/tui_test.go`:

```bash
cat > /tmp/tuistory_test.sh << 'TESTEOF'
#!/bin/bash
set -e

# Start the TUI in a tuistory session
tuistory -s gh-projects --cols 120 --rows 36 -- ./gh-projects

# Wait for it to start (loading state)
tuistory -s gh-projects wait "Loading" --timeout 5000

# Take initial snapshot
tuistory -s gh-projects snapshot --trim > /tmp/gh_projects_initial.txt

# Check the initial state
echo "=== Initial State ==="
tuistory -s gh-projects read -s gh-projects

# Press 'q' to quit
tuistory -s gh-projects press q

# Wait for process to exit
tuistory -s gh-projects wait-exit --timeout 3000

echo "=== TUI Integration Test Complete ==="
TESTEOF
chmod +x /tmp/tuistory_test.sh
```

- [ ] **Step 4: Run tuistory integration test**

```bash
tuistory -s gh-projects --cols 120 --rows 36 -- ./gh-projects

# Wait for loading
tuistory -s gh-projects wait "Loading" --timeout 5000

# Snapshot initial state
tuistory -s gh-projects snapshot --trim

# Press 'q' to quit
tuistory -s gh-projects press q
tuistory -s gh-projects wait-exit --timeout 3000
```

Expected: TUI launches, shows loading/projects, exits cleanly

- [ ] **Step 5: Commit**

```bash
git add test/
git commit -m "test: add TUI integration tests with tuistory"
```

---

## Task 12: Run All Tests and Final Verification

- [ ] **Step 1: Run all unit tests**

Run: `go test ./... -v`
Expected: ALL PASS

- [ ] **Step 2: Verify build**

Run: `go build -o gh-projects ./cmd/`
Expected: Binary created

- [ ] **Step 3: Install as gh extension**

Run: `gh extension install ./gh-projects`
Expected: Extension installed

- [ ] **Step 4: Manual smoke test**

Run: `gh projects`
- Picker loads with projects
- Select a project → Board view renders
- Press `v` → switches to Table view
- Press `?` → palette opens
- Press `q` → quits

- [ ] **Step 5: Commit final state**

```bash
git add -A
git commit -m "chore: final verification and cleanup"
```

---

## Task 13: README

**Files:**
- Create: `README.md`

- [ ] **Step 1: Write README**

Create `README.md`:

```markdown
# gh projects

A GitHub CLI extension that displays GitHub Projects (v2) as an interactive terminal UI.

## Features

- **Board view** — Kanban-style columns by status
- **Table view** — Spreadsheet-style sortable rows
- **Keyboard-driven** — Full keyboard navigation, no mouse needed
- **Multi-project** — Switch between projects with Ctrl+Tab
- **Persistent cache** — Fast repeat loads
- **Action palette** — Discoverable shortcuts with `?`

## Installation

```bash
gh extension install youruser/gh-projects
```

## Usage

```bash
gh projects
```

## Keybindings

| Key | Action |
|-----|--------|
| `↑/↓` or `j/k` | Navigate |
| `←/→` or `h/l` | Switch columns |
| `Shift+←/→` | Move card to column |
| `v` | Toggle Board/Table |
| `e` | Edit field |
| `/` | Search/filter |
| `s` | Sort column (table) |
| `?` | Action palette |
| `Ctrl+Tab` | Next project |
| `R` | Refresh from API |
| `q` | Quit |

## Requirements

- [GitHub CLI](https://cli.github.com/) installed and authenticated
- Go 1.21+ (for building from source)

## License

MIT
```

- [ ] **Step 2: Commit**

```bash
git add README.md
git commit -m "docs: add README with installation and usage instructions"
```
