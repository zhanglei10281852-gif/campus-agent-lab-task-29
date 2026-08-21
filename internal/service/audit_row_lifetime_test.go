package service

import (
	"testing"

	"github.com/zhanglei10281852-gif/campus-agent-lab-go/internal/repository"
)

func TestAuditQueryMaterializesRowsInsideReadScope(t *testing.T) {
	f := newServiceFixture(t)
	page, err := f.services.Query.Audit(f.as(f.agent_developer), repository.AuditFilter{Page: repository.PageRequest{Limit: 100}})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total == 0 || len(page.Items) == 0 {
		t.Fatalf("audit rows were not materialized: %+v", page)
	}
	for _, event := range page.Items {
		if event.ID == "" {
			t.Fatalf("empty event in page: %+v", page.Items)
		}
	}
}
