package ai

import "context"

// Summarizer generates plain-English incident summaries from raw JSON context.
type Summarizer interface {
	SummarizeIncident(ctx context.Context, rawContext string) (string, error)
}

const incidentSystemPrompt = "You are an SRE assistant. Summarize observability incidents in 2-4 plain-English sentences for on-call engineers. Mention service, severity drivers, and key metrics."
