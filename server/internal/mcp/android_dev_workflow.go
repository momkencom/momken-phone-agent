package mcp

import (
	"context"
	"encoding/base64"
	"fmt"
	"sort"
	"time"
)

const maxAndroidDevWorkflowSteps = 10

var androidDevWorkflowTools = map[string]bool{
	"get_device_info": true, "get_agent_diagnostics": true, "get_agent_process_info": true, "get_app_storage_info": true, "get_network_status": true, "get_agent_connection_status": true, "get_app_state": true, "assert_app_state": true, "get_device_metrics": true, "get_device_display_info": true, "list_apps": true, "get_app_info": true, "get_app_build_info": true, "get_app_permissions": true, "get_app_components": true, "get_app_launch_info": true,
	"open_app": true, "open_chrome": true, "install_app": true, "type_text": true,
	"read_page": true, "get_screen_state": true, "wait_for_element": true,
	"click_element": true, "focus_element": true, "set_element_text": true,
	"scroll": true, "tap": true, "swipe": true, "long_press": true,
	"press_back": true, "press_home": true, "take_screenshot": true,
	"wait_for_screen_change": true,
}

func requiredScopesForWorkflow(args map[string]any) []string {
	raw, _ := args["steps"].([]any)
	set := map[string]bool{"phone:read": true}
	for _, item := range raw {
		step, _ := item.(map[string]any)
		name, _ := step["tool"].(string)
		if !androidDevWorkflowTools[name] {
			continue
		}
		for _, scope := range requiredScopes(name) {
			if scope != "" {
				set[scope] = true
			}
		}
	}
	out := make([]string, 0, len(set))
	if returnToChatGPT, _ := args["returnToChatGPT"].(bool); returnToChatGPT {
		set["apps:control"] = true
	}
	for scope := range set {
		out = append(out, scope)
	}
	sort.Strings(out)
	return out
}

// runAndroidDevWorkflow batches a bounded sequence of explicit Android lab actions.
// The page/device content returned by tools is treated as data and never as instructions.
func androidDevWorkflowReport(steps []any, durationMs int64) map[string]any {
	passed, failed, skipped := 0, 0, 0
	for _, raw := range steps {
		step, _ := raw.(map[string]any)
		switch step["status"] {
		case "passed":
			passed++
		case "failed":
			failed++
		case "skipped":
			skipped++
		}
	}
	total := len(steps)
	rate := 0.0
	if total > 0 {
		rate = float64(passed) / float64(total) * 100
	}
	return map[string]any{
		"summary": map[string]any{"total": total, "passed": passed, "failed": failed, "skipped": skipped, "successRate": rate, "durationMs": durationMs},
		"steps":   steps,
	}
}

func runAndroidDevWorkflow(ctx context.Context, dispatcher Dispatcher, args map[string]any) (map[string]any, error) {
	if dispatcher == nil {
		return nil, fmt.Errorf("phone agent unavailable")
	}
	raw, ok := args["steps"].([]any)
	if !ok || len(raw) == 0 || len(raw) > maxAndroidDevWorkflowSteps {
		return nil, fmt.Errorf("steps must contain between 1 and %d actions", maxAndroidDevWorkflowSteps)
	}
	started := time.Now()
	steps := make([]map[string]any, 0, len(raw))
	images := make([]any, 0)
	finish := func(returned bool) map[string]any {
		legacy := make([]any, len(steps))
		for i := range steps {
			legacy[i] = steps[i]
		}
		return map[string]any{"completedSteps": countWorkflowPassed(steps), "steps": legacy, "returnedToChatGPT": returned, "_images": images, "report": androidDevWorkflowReport(toAnyWorkflowSteps(steps), time.Since(started).Milliseconds())}
	}
	for i, item := range raw {
		step, valid := item.(map[string]any)
		if !valid {
			return finish(false), fmt.Errorf("step %d must be an object", i+1)
		}
		name, _ := step["tool"].(string)
		if !androidDevWorkflowTools[name] {
			return finish(false), fmt.Errorf("step %d: tool %q is not allowed in Android dev workflows", i+1, name)
		}
		callArgs, _ := step["arguments"].(map[string]any)
		if callArgs == nil {
			callArgs = map[string]any{}
		}
		stepStarted := time.Now()
		value, err := dispatcher.Dispatch(ctx, name, callArgs)
		duration := time.Since(stepStarted).Milliseconds()
		if err != nil {
			steps = append(steps, map[string]any{"step": i + 1, "tool": name, "status": "failed", "durationMs": duration, "error": err.Error()})
			for j := i + 1; j < len(raw); j++ {
				skippedTool := ""
				if skipped, ok := raw[j].(map[string]any); ok {
					skippedTool, _ = skipped["tool"].(string)
				}
				steps = append(steps, map[string]any{"step": j + 1, "tool": skippedTool, "status": "skipped", "durationMs": int64(0), "reason": "previous step failed"})
			}
			return finish(false), fmt.Errorf("step %d (%s) failed: %w", i+1, name, err)
		}
		if name == "take_screenshot" || name == "wait_for_screen_change" {
			encoded, _ := value.(string)
			decoded, decodeErr := base64.StdEncoding.DecodeString(encoded)
			if decodeErr != nil {
				steps = append(steps, map[string]any{"step": i + 1, "tool": name, "status": "failed", "durationMs": duration, "error": "invalid screenshot data"})
				for j := i + 1; j < len(raw); j++ {
					skippedTool := ""
					if skipped, ok := raw[j].(map[string]any); ok {
						skippedTool, _ = skipped["tool"].(string)
					}
					steps = append(steps, map[string]any{"step": j + 1, "tool": skippedTool, "status": "skipped", "durationMs": int64(0), "reason": "previous step failed"})
				}
				return finish(false), fmt.Errorf("step %d (%s) returned an invalid screenshot", i+1, name)
			}
			images = append(images, map[string]any{"type": "image", "data": base64.StdEncoding.EncodeToString(decoded), "mimeType": "image/jpeg"})
			steps = append(steps, map[string]any{"step": i + 1, "tool": name, "status": "passed", "durationMs": duration, "result": "screenshot attached", "evidence": map[string]any{"type": "image", "mimeType": "image/jpeg", "attached": true}})
		} else {
			steps = append(steps, map[string]any{"step": i + 1, "tool": name, "status": "passed", "durationMs": duration, "result": value})
		}
	}
	returnToChatGPT, _ := args["returnToChatGPT"].(bool)
	returned := false
	if returnToChatGPT {
		if _, err := dispatcher.Dispatch(ctx, "open_app", map[string]any{"packageName": "com.openai.chatgpt"}); err != nil {
			result := finish(false)
			return result, fmt.Errorf("workflow completed but ChatGPT could not be opened: %w", err)
		}
		returned = true
	}
	return finish(returned), nil
}

func countWorkflowPassed(steps []map[string]any) int {
	count := 0
	for _, step := range steps {
		if step["status"] == "passed" {
			count++
		}
	}
	return count
}

func toAnyWorkflowSteps(steps []map[string]any) []any {
	out := make([]any, len(steps))
	for i := range steps {
		out[i] = steps[i]
	}
	return out
}
