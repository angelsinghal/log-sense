package ai

import (
	"context"
	"fmt"
	"log/slog"
)

// FallbackSummarizer tries the primary provider first, then falls back automatically.
type FallbackSummarizer struct {
	primary  Summarizer
	fallback Summarizer
	logger   *slog.Logger
}

var _ Summarizer = (*FallbackSummarizer)(nil)

func NewFallbackSummarizer(openAIKey, geminiKey string, logger *slog.Logger) *FallbackSummarizer {
	if logger == nil {
		logger = slog.Default()
	}

	return &FallbackSummarizer{
		primary:  NewOpenAIClient(openAIKey),
		fallback: NewGeminiClient(geminiKey),
		logger:   logger,
	}
}

func (f *FallbackSummarizer) SummarizeIncident(ctx context.Context, rawContext string) (string, error) {
	summary, err := f.primary.SummarizeIncident(ctx, rawContext)
	if err == nil {
		f.logger.Debug("incident summary generated", "provider", "openai")
		return summary, nil
	}

	f.logger.Warn("primary summarizer failed, trying fallback", "provider", "openai", "error", err)

	summary, fallbackErr := f.fallback.SummarizeIncident(ctx, rawContext)
	if fallbackErr == nil {
		f.logger.Debug("incident summary generated", "provider", "gemini")
		return summary, nil
	}

	return "", fmt.Errorf("all summarizers failed: openai=%v; gemini=%v", err, fallbackErr)
}

// HasConfiguredProvider reports whether at least one API key is set.
func HasConfiguredProvider(openAIKey, geminiKey string) bool {
	return openAIKey != "" || geminiKey != ""
}
