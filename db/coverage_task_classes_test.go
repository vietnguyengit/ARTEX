package db

import (
	"slices"
	"testing"
)

// PG: task-level coverage_risk_classes join the ledger's mandatory set — the same
// union frontier seeding uses — deduped against goal vulnclass, so a driver pins
// the class vocabulary at task creation and goal mode keeps its semantics.
func TestCoverageTaskClassesJoinMandatory(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		SkipPGUnavailable(t, err)
	}
	// Registered FIRST so it runs LAST, after the row cleanup below.
	t.Cleanup(func() { d.Close() })
	task, err := d.CreateTaskWithOptions("coverage task classes", "g", TaskCreateOptions{
		CoverageRiskClasses: []string{"info_disclosure", "sqli", "xss"},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cleanupErr(t, "task", d.DeleteTask(task.ID)) })
	as, store := d.Assets(), d.Exploration(task.ExplorationID)
	// Both goal classes normalise to classes the task already carries: one
	// obligation per class, never two.
	if _, err := store.AddGoal(map[string]any{"text": "g sqli", "vulnclass": "SQLi"}, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.AddGoal(map[string]any{"text": "g xss", "vulnclass": "XSS"}, "test"); err != nil {
		t.Fatal(err)
	}
	if err := as.RecordCoverage(task.ID, CoverageEntry{Surface: "/q", RiskArea: "sqli", Outcome: OutcomeNoIssueFound, Evidence: "fact 7"}); err != nil {
		t.Fatal(err)
	}
	l, err := as.CoverageLedger(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"info_disclosure", "xss"}
	if !slices.Equal(l.Unexamined, want) {
		t.Fatalf("unexamined=%v, want %v", l.Unexamined, want)
	}
	var unrecorded []string
	for _, g := range l.Gaps {
		if g.Kind == GapUnrecordedRiskClass {
			unrecorded = append(unrecorded, g.RiskArea)
		}
		if g.RiskArea == "sqli" {
			t.Fatalf("recorded class carries a gap: %+v", g)
		}
	}
	if !slices.Equal(unrecorded, want) {
		t.Fatalf("unrecorded gaps=%v, want %v", unrecorded, want)
	}
}
