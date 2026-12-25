package aiagent

import "github.com/prometheus/client_golang/prometheus"

// aiagent-layer observability metrics (n9e_assistant_*), covering the tool loop
// and LLM call facets. All labels are bounded enums (tool = the builtin tool
// set; errtype / type = fixed sets), so cardinality stays low. Emission points
// live in the corresponding provider / loop paths.
var (
	// Tool failures. errtype is currently always "error": executeToolI prefixes
	// Go errors with "Error:" and some builtin tools return a JSON {"error":...}
	// body with err==nil; both are counted here.
	metricToolErrors = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "n9e", Subsystem: "assistant",
		Name: "tool_errors_total",
		Help: "Tool errors by tool name and error type.",
	}, []string{"tool", "errtype"})

	// Tool execution latency. Buckets extend past the stateless dispatch poll
	// (which can wait up to 300s).
	metricToolLatency = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "n9e", Subsystem: "assistant",
		Name:    "tool_latency_seconds",
		Help:    "Tool execution latency in seconds by tool name.",
		Buckets: []float64{.01, .05, .1, .25, .5, 1, 2.5, 5, 10, 30, 60, 120, 300},
	}, []string{"tool"})

	// Tool-loop iterations per turn (= LLM calls in that turn). Buckets extend
	// past the skill-driven max-iterations ceiling.
	metricLoopIterations = prometheus.NewHistogram(prometheus.HistogramOpts{
		Namespace: "n9e", Subsystem: "assistant",
		Name:    "loop_iterations_per_turn",
		Help:    "Tool-loop iterations per turn (histogram).",
		Buckets: []float64{1, 2, 3, 4, 5, 8, 12, 16, 24, 32, 48, 64},
	})

	// Turns force-truncated at the tool-loop iteration cap (spiral / dead-loop
	// signal).
	metricLoopTruncated = prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: "n9e", Subsystem: "assistant",
		Name: "loop_truncated_total",
		Help: "Turns that hit the tool-loop iteration cap and were force-truncated.",
	})

	// LLM token usage. Only input/output are emitted: total is their sum and is
	// zero on some OpenAI-compatible endpoints.
	metricLLMTokens = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "n9e", Subsystem: "assistant",
		Name: "llm_tokens_total",
		Help: "LLM token usage by type (input/output).",
	}, []string{"type"})
)

func init() {
	prometheus.MustRegister(
		metricToolErrors, metricToolLatency,
		metricLoopIterations, metricLoopTruncated,
		metricLLMTokens,
	)
}
