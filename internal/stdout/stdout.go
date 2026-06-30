package stdout

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	w  io.Writer = os.Stdout
	mu sync.RWMutex
)

// Writer returns the current stdout writer (real stdout or discard).
func Writer() io.Writer {
	mu.RLock()
	defer mu.RUnlock()
	return w
}

// PrintTraceSummary prints a one-line summary of the review to stdout.
func PrintTraceSummary(filesReviewed, commentsGenerated int64, inputTokens, outputTokens, totalTokens int64, cacheReadTokens, cacheWriteTokens int64, duration time.Duration) {
	elapsed := duration.Round(time.Second).String()
	if inputTokens > 0 || outputTokens > 0 {
		base := fmt.Sprintf("[ocr] Summary: %d file(s) reviewed, %d comment(s), ~%d token(s) used (input: ~%d, output: ~%d)",
			filesReviewed, commentsGenerated, totalTokens, inputTokens, outputTokens)
		if cacheReadTokens > 0 || cacheWriteTokens > 0 {
			base += fmt.Sprintf(", cache(read: ~%d, write: ~%d)", cacheReadTokens, cacheWriteTokens)
		}
		fmt.Fprintf(Writer(), "%s, %s elapsed\n", base, elapsed)
	} else {
		fmt.Fprintf(Writer(), "[ocr] Summary: %d file(s) reviewed, %d comment(s), ~%d token(s) used, %s elapsed\n",
			filesReviewed, commentsGenerated, totalTokens, elapsed)
	}
}

// PrintToolCallStarted prints a line when a tool begins execution.
// Args are summarized as key-value pairs (path, search terms, etc.).
func PrintToolCallStarted(toolName string, args map[string]any) {
	summary := summarizeArgs(args)
	if summary != "" {
		fmt.Fprintf(Writer(), "[ocr]   ▶ %s %s\n", toolName, summary)
	} else {
		fmt.Fprintf(Writer(), "[ocr]   ▶ %s\n", toolName)
	}
}

// PrintToolCallFinished prints a line when a tool finishes successfully.
func PrintToolCallFinished(toolName string, dur time.Duration) {
	fmt.Fprintf(Writer(), "[ocr]   ✔ %s (%s)\n", toolName, dur.Round(time.Millisecond).String())
}

// PrintToolCallError prints a line when a tool fails.
func PrintToolCallError(toolName string, err error) {
	fmt.Fprintf(os.Stderr, "[ocr]   ✘ %s failed: %v\n", toolName, err)
}

// summarizeArgs extracts a concise key=value summary from tool arguments.
func summarizeArgs(args map[string]any) string {
	parts := make([]string, 0, len(args))
	for k, v := range args {
		s := fmt.Sprint(v)
		switch k {
		case "path":
			return strconv.Quote(s)
		case "search", "query", "pattern":
			return strconv.Quote(s)
		default:
			if len(s) <= 50 {
				parts = append(parts, fmt.Sprintf("%s=%s", k, s))
			}
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, " ")
}

// Quiet replaces stdout with io.Discard and returns a cleanup function.
// Usage:
//
//	defer stdout.Quiet()()
//
// WARNING: Quiet must ONLY be called from the main goroutine, before spawning
// any concurrent work that writes to stdout, and its returned cleanup must be
// deferred in the same goroutine. Never call Quiet from multiple goroutines
// concurrently — it is not designed for nested or parallel silencing.
func Quiet() func() {
	mu.Lock()
	old := w
	w = io.Discard
	mu.Unlock()
	return func() {
		mu.Lock()
		w = old
		mu.Unlock()
	}
}
