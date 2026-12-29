package view

import (
	"testing"

	"github.com/galaxy-io/tempo/internal/temporal"
)

func TestStartDiff(t *testing.T) {
	workflows := []temporal.Workflow{
		{ID: "wf-0"},
		{ID: "wf-1"},
		{ID: "wf-2"},
	}

	tests := []struct {
		name         string
		selectedRows []int
		selectedRow  int
		wantA        string
		wantB        string
	}{
		{
			name:         "two rows selected - both workflows passed",
			selectedRows: []int{0, 2},
			selectedRow:  0,
			wantA:        "wf-0",
			wantB:        "wf-2",
		},
		{
			name:         "three rows selected - falls back to single",
			selectedRows: []int{0, 1, 2},
			selectedRow:  1,
			wantA:        "wf-1",
			wantB:        "",
		},
		{
			name:         "one row selected - falls back to single",
			selectedRows: []int{0},
			selectedRow:  0,
			wantA:        "wf-0",
			wantB:        "",
		},
		{
			name:         "no rows selected - uses current row",
			selectedRows: []int{},
			selectedRow:  1,
			wantA:        "wf-1",
			wantB:        "",
		},
		{
			name:         "no selection and invalid row - empty diff",
			selectedRows: []int{},
			selectedRow:  -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := NewApp()
			wl := newTestWorkflowList(app, workflows)
			markWorkflows(wl, tt.selectedRows...)
			wl.table.SelectRow(tt.selectedRow)

			wl.startDiff()

			diff, ok := app.JigApp().Pages().Current().(*WorkflowDiff)
			if !ok {
				t.Fatalf("current page = %T, want *WorkflowDiff", app.JigApp().Pages().Current())
			}

			gotA := ""
			if diff.workflowA != nil {
				gotA = diff.workflowA.ID
			}
			if gotA != tt.wantA {
				t.Errorf("workflowA.ID = %q, want %q", gotA, tt.wantA)
			}

			gotB := ""
			if diff.workflowB != nil {
				gotB = diff.workflowB.ID
			}
			if gotB != tt.wantB {
				t.Errorf("workflowB.ID = %q, want %q", gotB, tt.wantB)
			}
		})
	}
}
