# gh-projects TUI Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a GitHub CLI extension that renders GitHub Projects (v2) as an interactive TUI with kanban board and spreadsheet table views.

**Architecture:** Composable Bubble Tea models with a root layout managing header, swappable content (picker/board/table), and statusline. Each view is an independent `tea.Model` communicating via messages. Persistent disk cache for API responses.

**Tech Stack:** Go, Bubble Tea, Lip Gloss, Bubbles, gh CLI SDK (go-gh/v2)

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
│   │   └── keys.go                 # Cache key derivation
│   ├── model/
│   │   ├── project.go              # Project, Item, Field domain types
│   │   └── session.go              # App session state
│   ├── ui/
│   │   ├── root.go                 # RootModel
│   │   ├── header.go               # HeaderModel
│   │   ├── statusline.go           # StatuslineModel
│   │   ├── styles.go               # Lip Gloss theme
│   │   ├── picker.go               # ProjectPickerModel
│   │   ├── board.go                # BoardModel (kanban)
│   │   ├── table.go                # TableModel (spreadsheet)
│   │   └── palette.go              # Action palette overlay
│   └── keys/
│       └── keys.go                 # Key binding definitions
├── go.mod
├── go.sum
└── README.md
```

---

## Task 1: Project Scaffold and Domain Types

**Files:**
- Create: `go.mod`
- Create: `cmd/main.go`
- Create: `internal/model/project.go`
- Create: `internal/model/session.go`

- [ ] **Step 1: Initialize Go module**

```bash
cd /home/projects/gh-projects
go mod init github.com/youruser/gh-projects
```

- [ ] **Step 2: Create domain types**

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

// ProjectItemStatus represents item status
type ProjectItemStatus string

const (
	ItemOpen    ProjectItemStatus = "OPEN"
	ItemClosed  ProjectItemStatus = "CLOSED"
)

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
	ActiveIndex    int
	Projects       []*LoadedProject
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

- [ ] **Step 3: Create minimal entry point**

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

- [ ] **Step 4: Verify it compiles**

Run: `go build ./cmd/`
Expected: BUILD SUCCESS (no output)

- [ ] **Step 5: Commit**

```bash
git add go.mod cmd/main.go internal/
git commit -m "feat: scaffold project with domain types"
```

---

## Task 2: API Client and Types

**Files:**
- Create: `internal/api/types.go`
- Create: `internal/api/queries.go`
- Create: `internal/api/client.go`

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
	Name string `json:"name,omitempty"`
	Text string `json:"text,omitempty"`
	Number *float64 `json:"number,omitempty"`
	Date string `json:"date,omitempty"`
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

type MoveItemResponse struct {
	MoveProjectV2ItemWithinField struct {
		Item struct {
			ID string `json:"id"`
		} `json:"item"`
	} `json:"moveProjectV2ItemWithinField"`
}

type UpdateItemFieldResponse struct {
	UpdateProjectV2ItemFieldValue struct {
		ProjectV2Item struct {
			ID string `json:"id"`
		} `json:"projectV2Item"`
	} `json:"updateProjectV2ItemFieldValue"`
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

// ProjectListItem is a lightweight project reference for the picker
type ProjectListItem struct {
	ID     string
	Number int
	Title  string
	Closed bool
	Owner  string
	IsOrg  bool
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

	// Parse fields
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

	// Parse items
	for _, item := range p.Items.Nodes {
		pi := model.ProjectItem{
			ID:          item.ID,
			FieldValues: make(map[string]string),
		}

		// Extract content details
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

		// Extract field values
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

// MoveItem moves an item to a new field value (e.g., change status)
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

- [ ] **Step 4: Verify it compiles**

Run: `go build ./internal/...`
Expected: BUILD SUCCESS (no output)

- [ ] **Step 5: Commit**

```bash
git add internal/api/
git commit -m "feat: add API client with GraphQL queries and types"
```

---

## Task 3: Cache Layer

**Files:**
- Create: `internal/cache/cache.go`

- [ ] **Step 1: Create cache module**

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
	cacheDir     = ".cache/gh-projects"
	ttlDuration  = 5 * time.Minute
	indexFile    = "index.json"
)

// Cache provides persistent disk caching for project data
type Cache struct {
	dir string
}

// New creates a new cache instance using XDG cache directory
func New() (*Cache, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("get home dir: %w", err)
	}
	dir := filepath.Join(home, cacheDir)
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

	var entry IndexEntry
	indexPath := c.indexPath()
	indexData, err := os.ReadFile(indexPath)
	if err == nil {
		json.Unmarshal(indexData, &entry)
	}

	// Check if stale by looking at index
	var entries []IndexEntry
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

	// Update index
	return c.updateIndex(IndexEntry{
		Owner:     owner,
		Number:    number,
		Title:     title,
		FetchedAt: time.Now(),
	})
}

// Invalidate removes a cached project
func (c *Cache) Invalidate(owner string, number int) error {
	path := c.projectPath(owner, number)
	os.Remove(path)
	return nil
}

// InvalidateAll removes all cached data
func (c *Cache) InvalidateAll() error {
	return os.RemoveAll(c.dir)
}

func (c *Cache) projectPath(owner string, number int) string {
	return filepath.Join(c.dir, fmt.Sprintf("%s_%d.json", owner, number))
}

func (c *Cache) indexPath() string {
	return filepath.Join(c.dir, indexFile)
}

func (c *Cache) updateIndex(entry IndexEntry) error {
IndexPath := c.indexPath()
	var entries []IndexEntry

	data, err := os.ReadFile(IndexPath)
	if err == nil {
		json.Unmarshal(data, &entries)
	}

	// Update or append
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
	return os.WriteFile(IndexPath, jsonData, 0644)
}
```

- [ ] **Step 2: Verify it compiles**

Run: `go build ./internal/...`
Expected: BUILD SUCCESS

- [ ] **Step 3: Commit**

```bash
git add internal/cache/
git commit -m "feat: add persistent disk cache"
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
	Up         key.Binding
	Down       key.Binding
	Left       key.Binding
	Right      key.Binding
	MoveLeft   key.Binding
	MoveRight  key.Binding
	Select     key.Binding
	Edit       key.Binding
	Tab        key.Binding
	SwitchView key.Binding
	Search     key.Binding
	Sort       key.Binding
	Refresh    key.Binding
	Palette    key.Binding
	Quit       key.Binding
	Escape     key.Binding
	NextProject   key.Binding
	PrevProject   key.Binding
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
	// Colors
	ColorPrimary    = lipgloss.Color("170")
	ColorMuted      = lipgloss.Color("243")
	ColorSubtle     = lipgloss.Color("240")
	ColorBorder     = lipgloss.Color("238")
	ColorCardBg     = lipgloss.Color("235")
	ColorSelectedBg = lipgloss.Color("57")

	// Header styles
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

	// Column styles
	ColumnStyle = lipgloss.NewStyle().
			Padding(0, 1)

	ColumnHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("15")).
				Padding(0, 0).
				MarginBottom(1)

	// Card styles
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

	// Table styles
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

	// Statusline styles
	StatuslineStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243")).
			Padding(0, 1)

	// Action palette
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

	// Error toast
	ErrorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("1")).
			Bold(true).
			Padding(0, 1)
)
```

- [ ] **Step 3: Verify it compiles**

Run: `go build ./internal/...`
Expected: BUILD SUCCESS

- [ ] **Step 4: Commit**

```bash
git add internal/keys/ internal/ui/styles.go
git commit -m "feat: add key bindings and Lip Gloss styles"
```

---

## Task 5: Project Picker View

**Files:**
- Create: `internal/ui/picker.go`

- [ ] **Step 1: Create the picker model**

Create `internal/ui/picker.go`:

```go
package ui

import (
	"fmt"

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
	filtered []int // indices into projects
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
			// Filter: append char to filter string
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

func (m pickerModel) rebuildFilter() {
	m.filtered = nil
	for i, p := range m.projects {
		if m.filter == "" || contains(p.Title, m.filter) {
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

func contains(s, substr string) bool {
	return len(substr) <= len(s) && (s == substr || len(s) > 0 && containsLower(s, substr))
}

func containsLower(s, substr string) bool {
	s = toLower(s)
	substr = toLower(substr)
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func toLower(s string) string {
	b := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		b[i] = c
	}
	return string(b)
}
```

- [ ] **Step 2: Verify it compiles**

Run: `go build ./internal/...`
Expected: BUILD SUCCESS

- [ ] **Step 3: Commit**

```bash
git add internal/ui/picker.go
git commit -m "feat: add interactive project picker view"
```

---

## Task 6: Header and Statusline

**Files:**
- Create: `internal/ui/header.go`
- Create: `internal/ui/statusline.go`

- [ ] **Step 1: Create header model**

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

	// View mode tabs
	boardTab := HeaderTabStyle.Render("Board")
	tableTab := HeaderTabStyle.Render("Table")
	if m.viewMode == model.BoardView {
		boardTab = HeaderTabActiveStyle.Render("Board")
	} else {
		tableTab = HeaderTabActiveStyle.Render("Table")
	}

	tabs := fmt.Sprintf("%s %s", boardTab, tableTab)

	// Help hint
	help := StatuslineStyle.Render("? help")

	// Right-align help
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

- [ ] **Step 2: Create statusline model**

Create `internal/ui/statusline.go`:

```go
package ui

import (
	"fmt"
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
	m.errTimer = 180 // 3 seconds at 60fps
	return m, m.tickError()
}

func (m statuslineModel) tickError() tea.Cmd {
	if m.errTimer <= 0 {
		return nil
	}
	return tea.Tick(tea.Millisecond*50, func(t tea.Time) tea.Msg {
		return errorTickMsg{}
	})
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

- [ ] **Step 3: Verify it compiles**

Run: `go build ./internal/...`
Expected: BUILD SUCCESS

- [ ] **Step 4: Commit**

```bash
git add internal/ui/header.go internal/ui/statusline.go
git commit -m "feat: add header and statusline models"
```

---

## Task 7: Board View

**Files:**
- Create: `internal/ui/board.go`

- [ ] **Step 1: Create board model**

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
	project      *model.Project
	columnField  *model.ProjectField // field defining columns
	columns      []boardColumn
	activeCol    int
	activeCard   int
	width        int
	height       int
	searchFilter string
}

type boardColumn struct {
	option model.FieldOption
	items  []model.ProjectItem
}

func newBoardModel(proj *model.Project) boardModel {
	m := boardModel{
		project: proj,
	}

	// Find the first SINGLE_SELECT field for columns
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
		m.columns = append(m.columns, boardColumn{
			option: opt,
			items:  items,
		})
	}
}

func (m boardModel) Init() tea.Cmd {
	return nil
}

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

	// Optimistic update
	m.columns[m.activeCol].items = append(
		m.columns[m.activeCol].items[:m.activeCard],
		m.columns[m.activeCol].items[m.activeCard+1:]...,
	)
	m.columns[newCol].items = append(m.columns[newCol].items, item)

	m.clampCard()

	// Fire API mutation
	return m, moveItemCmd(
		m.project.ID,
		item.ID,
		m.columnField.ID,
		targetOption.ID,
	)
}

func (m boardModel) View() string {
	if m.columnField == nil {
		return "\n  No single-select field found. Cannot display board view."
	}

	if len(m.columns) == 0 {
		return "\n  No items in this project."
	}

	// Calculate column width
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

	// Column header with count
	header := ColumnHeaderStyle.Render(
		fmt.Sprintf("%s (%d)", col.option.Name, len(col.items)),
	)
	b = append(b, header)
	b = append(b, "")

	// Cards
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

	// Assignees
	if len(item.Assignees) > 0 {
		assignee := CardAssigneeStyle.Render("@" + item.Assignees[0])
		lines = append(lines, assignee)
	}

	return strings.Join(lines, "\n")
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

// moveItemCmd returns a tea.Cmd that performs the API mutation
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

// switchViewCmd returns a tea.Cmd to switch view mode
func switchViewCmd(mode model.ViewMode) tea.Cmd {
	return func() tea.Msg {
		return switchViewMsg{mode: mode}
	}
}

type switchViewMsg struct{ mode model.ViewMode }
```

- [ ] **Step 2: Verify it compiles**

Run: `go build ./internal/...`
Expected: BUILD SUCCESS

- [ ] **Step 3: Commit**

```bash
git add internal/ui/board.go
git commit -m "feat: add kanban board view with card movement"
```

---

## Task 8: Table View

**Files:**
- Create: `internal/ui/table.go`

- [ ] **Step 1: Create table model**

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
	project      *model.Project
	columns      []tableColumn
	cursor       int
	sortCol      int
	sortAsc      bool
	width        int
	height       int
	searchFilter string
}

type tableColumn struct {
	field model.ProjectField
}

func newTableModel(proj *model.Project) tableModel {
	m := tableModel{
		project: proj,
		sortCol: 0,
		sortAsc: true,
	}

	// Build columns from project fields
	for _, f := range proj.Fields {
		m.columns = append(m.columns, tableColumn{field: f})
	}

	return m
}

func (m tableModel) Init() tea.Cmd {
	return nil
}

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

	// Calculate column widths
	colWidths := make([]int, len(m.columns))
	availableWidth := m.width - 4 // margins
	if availableWidth < 40 {
		availableWidth = 80
	}

	// Fixed width for # column
	colWidths[0] = 6
	remaining := availableWidth - colWidths[0]

	for i := 1; i < len(m.columns); i++ {
		w := remaining / len(m.columns)
		if w < 12 {
			w = 12
		}
		colWidths[i] = w
	}

	// Header row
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

	// Data rows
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

	// Help line
	help := StatuslineStyle.Render("  ↑/↓ row  ←/→ col  s sort  v board  / search")

	return content + "\n\n" + help
}

func (m tableModel) resolveFieldValue(item model.ProjectItem, field model.ProjectField) string {
	val, ok := item.FieldValues[field.ID]
	if !ok {
		return ""
	}

	// Resolve single-select option name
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
	if len(s) > width {
		return s[:width-1] + "…"
	}
	// Pad to width
	return s + strings.Repeat(" ", width-len(s))
}
```

- [ ] **Step 2: Verify it compiles**

Run: `go build ./internal/...`
Expected: BUILD SUCCESS

- [ ] **Step 3: Commit**

```bash
git add internal/ui/table.go
git commit -m "feat: add table (spreadsheet) view"
```

---

## Task 9: Action Palette

**Files:**
- Create: `internal/ui/palette.go`

- [ ] **Step 1: Create palette model**

Create `internal/ui/palette.go`:

```go
package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/youruser/gh-projects/internal/keys"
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

- [ ] **Step 2: Verify it compiles**

Run: `go build ./internal/...`
Expected: BUILD SUCCESS

- [ ] **Step 3: Commit**

```bash
git add internal/ui/palette.go
git commit -m "feat: add action palette overlay"
```

---

## Task 10: Root Model and Main Entry Point

**Files:**
- Create: `internal/ui/root.go`
- Modify: `cmd/main.go`

- [ ] **Step 1: Create root model**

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
	c, _ := cache.New()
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
		// Default to current user; could be configurable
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
		// Palette toggle
		if key.Matches(msg, keys.Keys.Palette) {
			viewName := m.currentViewName()
			m.palette.toggle(viewName)
			return m, nil
		}

		// Escape closes palette
		if key.Matches(msg, keys.Keys.Escape) {
			if m.palette.visible {
				m.palette.visible = false
				return m, nil
			}
		}

		// If palette is open, ignore other keys
		if m.palette.visible {
			return m, nil
		}

		// Project switching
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

	case errorTickMsg:
		m.statusline.errTimer--
		if m.statusline.errTimer > 0 {
			cmds = append(cmds, m.statusline.tickError())
		}
	}

	// Route to active view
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

	// Build layout
	header := m.header.View()
	statusline := m.statusline.View()

	// Content area (header is 1 line, statusline is 2 lines)
	contentHeight := m.height - 3
	if contentHeight < 1 {
		contentHeight = 1
	}

	// Wrap content in viewport if needed
	var mainArea string
	if lipgloss.Height(content) > contentHeight {
		// Truncate from top for now (viewport would be better)
		lines := strings.Split(content, "\n")
		if len(lines) > contentHeight {
			lines = lines[len(lines)-contentHeight:]
		}
		mainArea = strings.Join(lines, "\n")
	} else {
		mainArea = content
	}

	// Palette overlay
	palette := m.palette.View()

	if palette != "" {
		// Center palette on screen
		palWidth := 44
		palHeight := 14
		x := (m.width - palWidth) / 2
		y := (m.height - palHeight) / 2
		if x < 0 {
			x = 0
		}
		if y < 0 {
			y = 0
		}

		// Simple overlay: just append palette below content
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

- [ ] **Step 2: Update main entry point**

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

- [ ] **Step 3: Verify it compiles**

Run: `go build ./cmd/`
Expected: BUILD SUCCESS

- [ ] **Step 4: Commit**

```bash
git add cmd/main.go internal/ui/root.go
git commit -m "feat: add root model and wire up TUI entry point"
```

---

## Task 11: Integration Test and Manual Verification

**Files:**
- Modify: `cmd/main.go` (if needed)

- [ ] **Step 1: Build the extension**

Run: `go build -o gh-projects ./cmd/`
Expected: Binary `gh-projects` created

- [ ] **Step 2: Install as gh extension**

Run: `gh extension install ./gh-projects`
Expected: Extension installed

- [ ] **Step 3: Test with a real project**

Run: `gh projects`
Expected: TUI launches, project picker loads

- [ ] **Step 4: Test board view**

Select a project → Board view loads with columns and cards
Navigate with arrow keys
Move a card with Shift+arrow

- [ ] **Step 5: Test table view**

Press `v` → switches to Table view
Navigate with arrow keys
Sort with `s`

- [ ] **Step 6: Test action palette**

Press `?` → palette opens with context-sensitive actions
Press `?` again → palette closes

- [ ] **Step 7: Commit final state**

```bash
git add -A
git commit -m "chore: integration test and manual verification"
```

---

## Task 12: README and Documentation

**Files:**
- Create: `README.md`

- [ ] **Step 1: Write README**

Create `README.md`:

```markdown
# gh projects

A GitHub CLI extension that displays GitHub Projects (v2) as an interactive terminal UI.

![Board View](docs/superpowers/specs/board-preview.png)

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
# Launch project picker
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
