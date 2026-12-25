package router

import "github.com/prometheus/client_golang/prometheus"

// Assistant-session observability metrics, n9e_ prefix + init() registration
// (aligned with aiagent/skill_gateway/metrics.go). All labels are bounded enums.
//
// metricAssistantPhaseLatency: per-phase latency of processAssistantMessage.
// phase takes 9 fixed values: history/llm_client/intent/validate_pre/
// agent_start/ttft/stream/persist/total; only phases that actually ran are
// emitted. Buckets extend past 10s because stream/persist/total routinely run
// tens of seconds to minutes.
var metricAssistantPhaseLatency = prometheus.NewHistogramVec(prometheus.HistogramOpts{
	Namespace: "n9e",
	Name:      "assistant_phase_latency_seconds",
	Help:      "Assistant per-phase latency in seconds (only phases that ran).",
	Buckets:   []float64{.01, .05, .1, .25, .5, 1, 2.5, 5, 10, 30, 60, 120, 300},
}, []string{"phase"})

// metricAssistantTurnTotal: per-turn terminal result. result takes 4 fixed
// values: success/error/halted/canceled.
var metricAssistantTurnTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
	Namespace: "n9e",
	Name:      "assistant_turn_total",
	Help:      "Assistant turns by terminal result.",
}, []string{"result"})

// metricAssistantChatCreated: assistant chat rows actually created (frontend
// new-chat endpoint and the EnsureAssistantChat A2A/MCP entry).
var metricAssistantChatCreated = prometheus.NewCounter(prometheus.CounterOpts{
	Namespace: "n9e",
	Name:      "assistant_chat_created_total",
	Help:      "Assistant chat rows created.",
})

// metricAssistantBusyReject: messages rejected while the chat lock is held by
// an in-flight turn.
var metricAssistantBusyReject = prometheus.NewCounter(prometheus.CounterOpts{
	Namespace: "n9e",
	Name:      "assistant_busy_reject_total",
	Help:      "Messages rejected because the chat was busy (lock held).",
})

// metricAssistantInflight: assistant turns currently in flight on this
// instance (+1 on entry, -1 on exit); summed across instances it is the
// cluster concurrency.
var metricAssistantInflight = prometheus.NewGauge(prometheus.GaugeOpts{
	Namespace: "n9e",
	Name:      "assistant_inflight_turns",
	Help:      "Assistant turns currently in flight on this instance.",
})

// metricAssistantInterruptResolved: human-in-the-loop interrupts resolved by
// decision (approve/reject/input, see router_ai_interrupt.go).
var metricAssistantInterruptResolved = prometheus.NewCounterVec(prometheus.CounterOpts{
	Namespace: "n9e",
	Name:      "assistant_interrupt_resolved_total",
	Help:      "Human-in-the-loop interrupts resolved by decision.",
}, []string{"decision"})

func init() {
	prometheus.MustRegister(
		metricAssistantPhaseLatency, metricAssistantTurnTotal,
		metricAssistantBusyReject, metricAssistantInflight,
		metricAssistantInterruptResolved, metricAssistantChatCreated,
	)
}
