package mcp

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

type androidWorkflowFake struct {
	names []string
	args  []map[string]any
	errAt int
	err   error
}

func (f *androidWorkflowFake) Dispatch(_ context.Context, name string, args map[string]any) (any, error) {
	f.names = append(f.names, name)
	f.args = append(f.args, args)
	if f.err != nil && len(f.names) == f.errAt {
		return nil, f.err
	}
	return "ok", nil
}

func TestAndroidDevWorkflowRunsApprovedToolsInOrder(t *testing.T) {
	f := &androidWorkflowFake{}
	result, err := runAndroidDevWorkflow(context.Background(), f, map[string]any{
		"steps": []any{
			map[string]any{"tool": "open_app", "arguments": map[string]any{"packageName": "com.android.settings"}},
			map[string]any{"tool": "get_screen_state", "arguments": map[string]any{}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(f.names, []string{"open_app", "get_screen_state"}) {
		t.Fatalf("dispatch order=%v", f.names)
	}
	if result["completedSteps"] != 2 {
		t.Fatalf("result=%v", result)
	}
}

func TestAndroidDevWorkflowRejectsUnapprovedToolAndStopsOnFailure(t *testing.T) {
	f := &androidWorkflowFake{}
	_, err := runAndroidDevWorkflow(context.Background(), f, map[string]any{"steps": []any{map[string]any{"tool": "delete_file", "arguments": map[string]any{"name": "x"}}}})
	if err == nil {
		t.Fatal("expected destructive tool to be rejected")
	}
	if len(f.names) != 0 {
		t.Fatalf("unexpected dispatch: %v", f.names)
	}
}

func TestAndroidDevWorkflowRequiresPerStepScopes(t *testing.T) {
	got := requiredScopesForWorkflow(map[string]any{"steps": []any{map[string]any{"tool": "open_app"}, map[string]any{"tool": "take_screenshot"}}})
	for _, want := range []string{"apps:control", "screen:capture"} {
		if !hasScope(got, want) {
			t.Fatalf("missing %s in %v", want, got)
		}
	}
}

func TestAndroidDevWorkflowReturnToChatGPTRequiresAppControl(t *testing.T) {
	got := requiredScopesForWorkflow(map[string]any{"steps": []any{map[string]any{"tool": "read_page"}}, "returnToChatGPT": true})
	if !hasScope(got, "apps:control") {
		t.Fatalf("returnToChatGPT must require apps:control, got %v", got)
	}
}

func TestAndroidDevWorkflowIncludesStructuredSuccessReport(t *testing.T) {
	f := &androidWorkflowFake{}
	result, err := runAndroidDevWorkflow(context.Background(), f, map[string]any{"steps": []any{
		map[string]any{"tool": "get_device_info"}, map[string]any{"tool": "get_screen_state"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	report, ok := result["report"].(map[string]any)
	if !ok {
		t.Fatalf("missing structured report: %#v", result)
	}
	summary := report["summary"].(map[string]any)
	if summary["total"] != 2 || summary["passed"] != 2 || summary["failed"] != 0 || summary["skipped"] != 0 {
		t.Fatalf("summary=%#v", summary)
	}
	if summary["successRate"] != 100.0 {
		t.Fatalf("successRate=%v", summary["successRate"])
	}
	steps := report["steps"].([]any)
	if steps[0].(map[string]any)["status"] != "passed" || steps[1].(map[string]any)["status"] != "passed" {
		t.Fatalf("steps=%#v", steps)
	}
}

func TestAndroidDevWorkflowReportMarksFailureAndRemainingStepsSkipped(t *testing.T) {
	f := &androidWorkflowFake{errAt: 2, err: errors.New("device disconnected")}
	result, err := runAndroidDevWorkflow(context.Background(), f, map[string]any{"steps": []any{
		map[string]any{"tool": "get_device_info"}, map[string]any{"tool": "get_screen_state"}, map[string]any{"tool": "take_screenshot"}, map[string]any{"tool": "list_apps"},
	}})
	if err == nil {
		t.Fatal("expected step failure")
	}
	report, ok := result["report"].(map[string]any)
	if !ok {
		t.Fatalf("missing report on failure: %#v", result)
	}
	summary := report["summary"].(map[string]any)
	if summary["passed"] != 1 || summary["failed"] != 1 || summary["skipped"] != 2 || summary["total"] != 4 {
		t.Fatalf("summary=%#v", summary)
	}
	steps := report["steps"].([]any)
	if steps[1].(map[string]any)["status"] != "failed" || steps[2].(map[string]any)["status"] != "skipped" {
		t.Fatalf("steps=%#v", steps)
	}
	if steps[1].(map[string]any)["error"] != "device disconnected" {
		t.Fatalf("failure detail=%#v", steps[1])
	}
}

func TestAndroidDevWorkflowReportHandlesZeroSteps(t *testing.T) {
	report := androidDevWorkflowReport(nil, 0)
	summary := report["summary"].(map[string]any)
	if summary["successRate"] != 0.0 || summary["total"] != 0 {
		t.Fatalf("summary=%#v", summary)
	}
}

func TestAndroidDevWorkflowReportIncludesScreenshotEvidence(t *testing.T) {
	result, err := runAndroidDevWorkflow(context.Background(), screenshotWorkflowFake{}, map[string]any{"steps": []any{map[string]any{"tool": "take_screenshot"}}})
	if err != nil {
		t.Fatal(err)
	}
	report := result["report"].(map[string]any)
	step := report["steps"].([]any)[0].(map[string]any)
	evidence := step["evidence"].(map[string]any)
	if step["status"] != "passed" || evidence["mimeType"] != "image/jpeg" || evidence["attached"] != true {
		t.Fatalf("step evidence=%#v", step)
	}
	if len(result["_images"].([]any)) != 1 {
		t.Fatalf("images=%#v", result["_images"])
	}
}

func TestAndroidDevWorkflowAllowsReadOnlyAppStateAssertion(t *testing.T) {
	if !androidDevWorkflowTools["assert_app_state"] {
		t.Fatal("assert_app_state must be available inside Android dev workflows")
	}
}

func TestAndroidDevWorkflowIncludesNewReadOnlyInspectionTools(t *testing.T) {
	for _, name := range []string{"get_agent_process_info", "get_app_storage_info", "get_network_status", "get_agent_connection_status", "get_app_build_info", "get_app_permissions", "get_device_display_info", "get_app_components", "get_app_launch_info"} {
		if !androidDevWorkflowTools[name] {
			t.Errorf("%s must be available inside Android dev workflows", name)
		}
	}
}
