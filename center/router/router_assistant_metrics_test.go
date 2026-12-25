package router

import (
	"context"
	"testing"

	"github.com/ccfos/nightingale/v6/aiagent"
	"github.com/ccfos/nightingale/v6/models"
	"github.com/ccfos/nightingale/v6/pkg/ctx"
	dto "github.com/prometheus/client_model/go"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// chatCreatedCount reads the current value of assistant_chat_created_total.
// Prometheus counters are global and never reset, so tests assert deltas against
// a baseline rather than absolute values to stay independent of run order.
func chatCreatedCount(t *testing.T) float64 {
	t.Helper()
	var m dto.Metric
	if err := metricAssistantChatCreated.Write(&m); err != nil {
		t.Fatalf("read assistant_chat_created_total: %v", err)
	}
	return m.GetCounter().GetValue()
}

// TestEnsureAssistantChatCountsOnlyCreationBranches locks the counting contract
// of assistant_chat_created_total at the EnsureAssistantChat entry: only the two
// branches that actually insert a chat row (supplied-id adopt + uuid new) count;
// returning an existing chat owned by the same user does not.
func TestEnsureAssistantChatCountsOnlyCreationBranches(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&models.AssistantChatRow{}); err != nil {
		t.Fatalf("migrate ai_assistant_chat: %v", err)
	}
	rt := &Router{Ctx: ctx.NewContext(context.Background(), db, true)}

	// 1) supplied-id creation branch +1.
	before := chatCreatedCount(t)
	if _, err := rt.EnsureAssistantChat(1, "chat-supplied-1", models.AssistantPageInfo{}); err != nil {
		t.Fatalf("EnsureAssistantChat supplied id: %v", err)
	}
	if got := chatCreatedCount(t) - before; got != 1 {
		t.Fatalf("supplied-id branch delta = %v, want 1", got)
	}

	// 2) existing chat owned by the same user -> early return, no count.
	before = chatCreatedCount(t)
	if _, err := rt.EnsureAssistantChat(1, "chat-supplied-1", models.AssistantPageInfo{}); err != nil {
		t.Fatalf("EnsureAssistantChat existing: %v", err)
	}
	if got := chatCreatedCount(t) - before; got != 0 {
		t.Fatalf("existing-chat delta = %v, want 0", got)
	}

	// 3) empty chatID -> uuid creation branch +1.
	before = chatCreatedCount(t)
	if _, err := rt.EnsureAssistantChat(1, "", models.AssistantPageInfo{}); err != nil {
		t.Fatalf("EnsureAssistantChat uuid: %v", err)
	}
	if got := chatCreatedCount(t) - before; got != 1 {
		t.Fatalf("uuid branch delta = %v, want 1", got)
	}
}

// turnResultCount reads the current value of assistant_turn_total for one
// terminal result.
func turnResultCount(t *testing.T, result string) float64 {
	t.Helper()
	var m dto.Metric
	if err := metricAssistantTurnTotal.WithLabelValues(result).Write(&m); err != nil {
		t.Fatalf("read assistant_turn_total{%s}: %v", result, err)
	}
	return m.GetCounter().GetValue()
}

func metricsTestRouter(t *testing.T) *Router {
	t.Helper()
	rt := r8bRouter(t, &models.AssistantMessageRow{})
	targetReadRedis(t, rt)
	rt.streamBus = aiagent.NewStreamBus(rt.Redis)
	return rt
}

// TestFinishMessageCountsErrorTurn locks the error terminal count.
func TestFinishMessageCountsErrorTurn(t *testing.T) {
	rt := metricsTestRouter(t)
	state := NewMessageState(rt.Redis, &models.AssistantMessage{ChatID: "chat", SeqID: 1})

	before := turnResultCount(t, "error")
	rt.finishMessage(state, "stream", 500, "boom")
	if got := turnResultCount(t, "error") - before; got != 1 {
		t.Fatalf("error delta = %v, want 1", got)
	}
}

// TestFinishMessageTimeoutCountsError locks the parentCtx timeout/shutdown path:
// -2 without a cancel marker counts as error (not a user cancel).
func TestFinishMessageTimeoutCountsError(t *testing.T) {
	rt := metricsTestRouter(t)
	state := NewMessageState(rt.Redis, &models.AssistantMessage{ChatID: "chat", SeqID: 2})

	before := turnResultCount(t, "error")
	rt.finishMessage(state, "stream", -2, "cancelled")
	if got := turnResultCount(t, "error") - before; got != 1 {
		t.Fatalf("timeout delta = %v, want 1", got)
	}
}
