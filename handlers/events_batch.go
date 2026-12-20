package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"go.laravel.com/web"
)

type EventItem struct {
	ID      string `json:"id"`
	Event   string `json:"event"`
	DelayMS int    `json:"delay_ms"`
}

type EventResult struct {
	Index      int    `json:"index"`
	ID         string `json:"id"`
	Event      string `json:"event"`
	Valid      bool   `json:"valid"`
	DurationMS int64  `json:"duration_ms"`
}

func EventBatchHandler(r *web.Request) *web.Response {
	var body struct {
		Events   []EventItem `json:"events"`
		Parallel *bool       `json:"parallel"`
		DelayMS  int         `json:"delay_ms"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Events) == 0 {
		return web.JSON(map[string]any{
			"ok":    false,
			"error": "events wajib diisi",
		}).WithStatus(http.StatusUnprocessableEntity)
	}

	if body.DelayMS > 0 {
		for i := range body.Events {
			if body.Events[i].DelayMS <= 0 {
				body.Events[i].DelayMS = body.DelayMS
			}
		}
	}

	parallel := body.Parallel == nil || *body.Parallel
	results := processEventBatch(body.Events, parallel)

	return web.JSON(map[string]any{
		"ok":       true,
		"parallel": parallel,
		"total":    len(results),
		"results":  results,
	})
}

func processEventBatch(events []EventItem, parallel bool) []EventResult {
	results := make([]EventResult, len(events))

	if !parallel {
		for i, item := range events {
			results[i] = processEvent(i, item)
		}

		return results
	}

	var wg sync.WaitGroup
	wg.Add(len(events))

	for i, item := range events {
		go func(index int, event EventItem) {
			defer wg.Done()
			results[index] = processEvent(index, event)
		}(i, item)
	}

	wg.Wait()
	return results
}

func processEvent(index int, item EventItem) EventResult {
	startedAt := time.Now()

	if item.DelayMS > 0 {
		time.Sleep(time.Duration(item.DelayMS) * time.Millisecond)
	}

	id := strings.TrimSpace(item.ID)
	eventName := strings.ToLower(strings.TrimSpace(item.Event))

	return EventResult{
		Index:      index,
		ID:         id,
		Event:      eventName,
		Valid:      id != "" && eventName != "",
		DurationMS: time.Since(startedAt).Milliseconds(),
	}
}