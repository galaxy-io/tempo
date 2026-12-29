package view

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/galaxy-io/tempo/internal/config"
	"github.com/galaxy-io/tempo/internal/temporal"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// batchProvider records the workflows that are cancelled or terminated.
type batchProvider struct {
	temporal.Provider
	calls chan string
}

func (p *batchProvider) IsConnected() bool                 { return true }
func (p *batchProvider) Config() temporal.ConnectionConfig { return temporal.ConnectionConfig{} }

func (p *batchProvider) ListNamespaces(context.Context) ([]temporal.Namespace, error) {
	return nil, nil
}

func (p *batchProvider) CancelWorkflow(_ context.Context, _, workflowID, runID, _ string) error {
	p.calls <- "cancel " + workflowID + "/" + runID
	return nil
}

func (p *batchProvider) TerminateWorkflow(_ context.Context, _, workflowID, runID, _ string) error {
	p.calls <- "terminate " + workflowID + "/" + runID
	return nil
}

func newTestWorkflowList(app *App, workflows []temporal.Workflow) *WorkflowList {
	wl := NewWorkflowListWithData(app, "default", workflows)
	app.JigApp().Pages().Push(wl)
	wl.populateTable()
	return wl
}

func pressKey(p tview.Primitive, key tcell.Key, r rune) {
	p.InputHandler()(tcell.NewEventKey(key, r, tcell.ModNone), func(tview.Primitive) {})
}

// markWorkflows enters selection mode and marks the workflows at the given list positions.
func markWorkflows(wl *WorkflowList, positions ...int) {
	pressKey(wl.table, tcell.KeyRune, 'v')
	for _, pos := range positions {
		wl.table.SelectRow(pos)
		pressKey(wl.table, tcell.KeyRune, ' ')
	}
}

func TestBatchActionsTargetMarkedWorkflows(t *testing.T) {
	for _, action := range []struct {
		name string
		key  rune
	}{
		{name: "cancel", key: 'c'},
		{name: "terminate", key: 'X'},
	} {
		for _, tt := range []struct {
			name    string
			marked  []int
			refresh bool // list is reloaded while the confirmation is open
			want    []string
		}{
			{name: "first row", marked: []int{0}, want: []string{"wf-a/run-a"}},
			{name: "last row", marked: []int{3}, want: []string{"wf-d/run-d"}},
			{name: "skips workflows that are not running", marked: []int{3, 1, 0}, want: []string{"wf-a/run-a", "wf-d/run-d"}},
			{name: "list refreshed before confirming", marked: []int{0}, refresh: true, want: []string{"wf-a/run-a"}},
		} {
			t.Run(action.name+"/"+tt.name, func(t *testing.T) {
				provider := &batchProvider{calls: make(chan string, 10)}
				app := NewAppWithProvider(provider, "default", config.DefaultConfig(), "")
				wl := newTestWorkflowList(app, []temporal.Workflow{
					{ID: "wf-a", RunID: "run-a", Status: "Running"},
					{ID: "wf-b", RunID: "run-b", Status: "Completed"},
					{ID: "wf-c", RunID: "run-c", Status: "Running"},
					{ID: "wf-d", RunID: "run-d", Status: "Running"},
				})

				markWorkflows(wl, tt.marked...)
				pressKey(wl.table, tcell.KeyRune, action.key)
				if tt.refresh {
					wl.workflows = append([]temporal.Workflow{
						{ID: "wf-new-1", RunID: "run-new-1", Status: "Running"},
						{ID: "wf-new-2", RunID: "run-new-2", Status: "Running"},
					}, wl.workflows...)
				}

				form := app.JigApp().GetApplication().GetFocus()
				pressKey(form, tcell.KeyRune, 'x')
				pressKey(form, tcell.KeyCtrlS, 0)

				for _, want := range tt.want {
					select {
					case got := <-provider.calls:
						if got != action.name+" "+want {
							t.Fatalf("got %q, want %q", got, action.name+" "+want)
						}
					case <-time.After(2 * time.Second):
						t.Fatalf("%s %s was never requested", action.name, want)
					}
				}
			})
		}
	}
}

func TestSelectionPreviewCountsMarkedWorkflows(t *testing.T) {
	wl := newTestWorkflowList(NewApp(), []temporal.Workflow{
		{ID: "wf-a", Status: "Running"},
		{ID: "wf-b", Status: "Completed"},
		{ID: "wf-c", Status: "Failed"},
	})

	markWorkflows(wl, 0, 2)

	text := wl.preview.GetText(true)
	for _, want := range []string{"2 workflow(s)", "Running: 1", "Completed: 0", "Failed: 1"} {
		if !strings.Contains(text, want) {
			t.Errorf("preview does not contain %q:\n%s", want, text)
		}
	}
}
