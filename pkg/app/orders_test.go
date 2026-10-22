package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOrderLifecycle(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "orders_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	store, err := NewOrderStore(tmpDir)
	if err != nil {
		t.Fatalf("NewOrderStore: %v", err)
	}

	// 1. Catalog check
	catalog := store.Catalog()
	if len(catalog) == 0 {
		t.Fatal("expected non-empty service catalog")
	}

	// 2. Create order
	req := NewOrderReq{
		ClientName:   "Jane Doe",
		ClientEmail:  "jane@example.com",
		ServiceType:  "google_campaign",
		Priority:     "HIGH",
		Requirements: "Create high-intent Google search campaign for legal services",
		Quantity:     1,
	}

	order, autoReply, err := store.Create(req)
	if err != nil {
		t.Fatalf("store.Create: %v", err)
	}
	if order.ID == "" || order.Ref == "" {
		t.Fatalf("expected non-empty ID and Ref, got ID=%q Ref=%q", order.ID, order.Ref)
	}
	if order.Status != StNew {
		t.Fatalf("expected initial status %s, got %s", StNew, order.Status)
	}
	if autoReply == "" {
		t.Fatal("expected non-empty autoReply")
	}

	// 3. Public view sanitization
	pub := order.PublicView()
	if pub.Assignee != "" {
		t.Errorf("public view should hide assignee, got %q", pub.Assignee)
	}
	for _, ev := range pub.Timeline {
		if ev.Internal {
			t.Errorf("public view should hide internal events, found one: %+v", ev)
		}
	}

	// 4. Advance: NEW -> QUEUED
	adv1, err := store.Advance(order.ID, StQueued, "Slotted into production queue", nil)
	if err != nil {
		t.Fatalf("advance to QUEUED: %v", err)
	}
	if adv1.Status != StQueued {
		t.Fatalf("expected status %s, got %s", StQueued, adv1.Status)
	}

	// 5. Advance: QUEUED -> IN_PROGRESS
	adv2, err := store.Advance(order.ID, StInProgress, "Specialist assigned and working", nil)
	if err != nil {
		t.Fatalf("advance to IN_PROGRESS: %v", err)
	}
	if adv2.Status != StInProgress {
		t.Fatalf("expected status %s, got %s", StInProgress, adv2.Status)
	}

	// 6. Client comment
	cmt, err := store.ClientComment(order.ID, "Please target New York metro area specifically")
	if err != nil {
		t.Fatalf("ClientComment: %v", err)
	}
	if len(cmt.Timeline) == 0 {
		t.Fatal("expected timeline events after comment")
	}

	// 7. Advance: IN_PROGRESS -> REVIEW
	adv3, err := store.Advance(order.ID, StReview, "Internal QA review", nil)
	if err != nil {
		t.Fatalf("advance to REVIEW: %v", err)
	}
	if adv3.Status != StReview {
		t.Fatalf("expected status %s, got %s", StReview, adv3.Status)
	}

	// 8. Advance: REVIEW -> DELIVERED
	deliveryData := map[string]any{
		"campaignId":   "camp-test-123",
		"deliveryNote": "All search ad groups and extensions created in GHL",
	}
	adv4, err := store.Advance(order.ID, StDelivered, "Delivered to client portal", deliveryData)
	if err != nil {
		t.Fatalf("advance to DELIVERED: %v", err)
	}
	if adv4.Status != StDelivered {
		t.Fatalf("expected status %s, got %s", StDelivered, adv4.Status)
	}
	if adv4.DeliverableCampaignID != "camp-test-123" {
		t.Fatalf("expected campaign ID camp-test-123, got %q", adv4.DeliverableCampaignID)
	}

	// 9. Client tweak reopening delivered order
	reopened, err := store.ClientComment(order.ID, "Can we adjust the headline slightly?")
	if err != nil {
		t.Fatalf("ClientComment on delivered order: %v", err)
	}
	if reopened.Status != StInProgress {
		t.Fatalf("client comment on delivered order should reopen to IN_PROGRESS, got %s", reopened.Status)
	}
	if reopened.RevisionCount != 2 {
		t.Fatalf("expected RevisionCount=2, got %d", reopened.RevisionCount)
	}

	// Re-deliver
	_, err = store.Advance(order.ID, StDelivered, "Updated headline deliverable", nil)
	if err != nil {
		t.Fatalf("re-advance to DELIVERED: %v", err)
	}

	// 10. Rate and close
	closed, err := store.RateAndClose(order.ID, 5, "Outstanding service and quick turnaround!")
	if err != nil {
		t.Fatalf("RateAndClose: %v", err)
	}
	if closed.Status != StCompleted {
		t.Fatalf("expected status %s, got %s", StCompleted, closed.Status)
	}
	if closed.Rating != 5 {
		t.Fatalf("expected rating 5, got %d", closed.Rating)
	}

	// 11. Stats check
	stats := store.Stats()
	if stats.Total != 1 {
		t.Fatalf("expected total orders 1, got %d", stats.Total)
	}
	if stats.Delivered != 1 {
		t.Fatalf("expected delivered orders 1, got %d", stats.Delivered)
	}
	if stats.AvgRating != 5.0 {
		t.Fatalf("expected avg rating 5.0, got %f", stats.AvgRating)
	}

	// 12. Persistence check: reload from disk
	reloaded, err := NewOrderStore(tmpDir)
	if err != nil {
		t.Fatalf("reloading order store: %v", err)
	}
	got, ok := reloaded.Get(order.ID)
	if !ok {
		t.Fatalf("expected order %s to persist on disk", order.ID)
	}
	if got.Status != StCompleted || got.Rating != 5 {
		t.Fatalf("persisted order mismatch: status=%s, rating=%d", got.Status, got.Rating)
	}

	// Verify orders.json exists
	if _, err := os.Stat(filepath.Join(tmpDir, "orders.json")); err != nil {
		t.Fatalf("orders.json missing: %v", err)
	}
}

func TestOrderValidationAndCancellation(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "orders_cancel_*")
	if err != nil {
		t.Fatalf("temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	store, err := NewOrderStore(tmpDir)
	if err != nil {
		t.Fatalf("NewOrderStore: %v", err)
	}

	// Invalid order: missing client name
	_, _, err = store.Create(NewOrderReq{
		ClientEmail:  "test@example.com",
		ServiceType:  "google_campaign",
		Requirements: "Valid reqs",
	})
	if err == nil {
		t.Fatal("expected error for missing client name")
	}

	// Invalid order: unknown service
	_, _, err = store.Create(NewOrderReq{
		ClientName:   "Test",
		ClientEmail:  "test@example.com",
		ServiceType:  "unknown_service_xyz",
		Requirements: "Valid reqs",
	})
	if err == nil {
		t.Fatal("expected error for unknown service")
	}

	// Valid order for cancellation
	order, _, err := store.Create(NewOrderReq{
		ClientName:   "Alice",
		ClientEmail:  "alice@example.com",
		ServiceType:  "custom",
		Requirements: "Custom ads proposal",
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}

	cancelled, err := store.Cancel(order.ID, "Client requested cancellation due to budget constraints")
	if err != nil {
		t.Fatalf("cancel order: %v", err)
	}
	if cancelled.Status != StCancelled {
		t.Fatalf("expected status %s, got %s", StCancelled, cancelled.Status)
	}

	// Attempting to advance a cancelled order should fail
	_, err = store.Advance(order.ID, StInProgress, "Should fail", nil)
	if err == nil {
		t.Fatal("expected error when advancing cancelled order")
	}
}
