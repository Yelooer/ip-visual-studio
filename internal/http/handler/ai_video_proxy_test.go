package handler

import (
	"encoding/json"
	"testing"
	projectdomain "videoBackend/internal/domain/projects"
	settingsdomain "videoBackend/internal/domain/settings"
)

func TestBuildVideoTaskStatusURLsPrefersVideoQuery(t *testing.T) {
	profile := &aiVideoProfile{
		APIURL: "https://api.kegeai.top/v1/video/create",
		Extra: map[string]any{
			"task_status_url": "https://fallback.example.com/tasks/{task_id}",
		},
	}

	taskID := "omni-flash_X:task_rtBYtYpVZIpUvyNKMreqeThbTkzlGePN"
	got := buildVideoTaskStatusURLs(profile, taskID)
	want := "https://api.kegeai.top/v1/video/query?id=omni-flash_X%3Atask_rtBYtYpVZIpUvyNKMreqeThbTkzlGePN"

	if len(got) == 0 {
		t.Fatalf("expected at least one task status url")
	}
	if got[0] != want {
		t.Fatalf("unexpected first task status url: got %q want %q", got[0], want)
	}
}

func TestExtractVideoURL(t *testing.T) {
	result := map[string]interface{}{
		"id":        "task-1",
		"status":    "completed",
		"video_url": "https://cdn.example.com/video.mp4",
	}

	if got := extractVideoURL(result); got != "https://cdn.example.com/video.mp4" {
		t.Fatalf("unexpected video url: got %q", got)
	}
}

func TestNormalizeVideoItemsUsesTopLevelVideoURL(t *testing.T) {
	result := map[string]interface{}{
		"id":        "task-1",
		"status":    "completed",
		"video_url": "https://cdn.example.com/video.mp4",
	}

	items := normalizeVideoItems(result)
	if len(items) != 1 {
		t.Fatalf("expected 1 video item, got %d", len(items))
	}
	if got := stringValueFromAny(items[0]["url"]); got != "https://cdn.example.com/video.mp4" {
		t.Fatalf("unexpected normalized url: got %q", got)
	}
}

func TestMergeVideoItemsSortsLatestFirstAndDedupes(t *testing.T) {
	existing := []map[string]interface{}{
		{
			"task_id":            "task-a",
			"url":                "https://cdn.example.com/a.mp4",
			"status_update_time": 1000,
			"created_at":         "1970-01-01T00:00:01Z",
			"generated_id":       "generated-a",
		},
	}
	newItems := []map[string]interface{}{
		{
			"task_id":            "task-b",
			"url":                "https://cdn.example.com/b.mp4",
			"status_update_time": 3000,
		},
		{
			"task_id":            "task-a",
			"url":                "https://cdn.example.com/a.mp4",
			"status_update_time": 1000,
		},
	}

	merged := mergeVideoItems(existing, newItems)
	if len(merged) != 2 {
		t.Fatalf("expected 2 merged items, got %d", len(merged))
	}
	if got := stringValueFromAny(merged[0]["task_id"]); got != "task-b" {
		t.Fatalf("expected latest task first, got %q", got)
	}
	if got := stringValueFromAny(merged[1]["task_id"]); got != "task-a" {
		t.Fatalf("expected deduped task second, got %q", got)
	}
}

func TestMergeVideoStageResponseKeepsQueuedTaskIndependentFromExistingVideos(t *testing.T) {
	existingOutput := map[string]interface{}{
		"task_id": "task-old",
		"status":  "completed",
		"videos": []map[string]interface{}{
			{
				"task_id":    "task-old",
				"url":        "/api/v1/content/storage/video/old.mp4",
				"created_at": "2026-06-04T06:42:26Z",
			},
		},
		"content": map[string]interface{}{
			"video_url": "/api/v1/content/storage/video/old.mp4",
		},
	}
	encodedOutput, err := json.Marshal(existingOutput)
	if err != nil {
		t.Fatalf("marshal existing output: %v", err)
	}

	merged, err := mergeVideoStageResponse(&projectdomain.ProjectStage{OutputData: encodedOutput}, map[string]interface{}{
		"id":      "vidtask-new",
		"task_id": "task-new",
		"status":  "queued",
	})
	if err != nil {
		t.Fatalf("merge response: %v", err)
	}

	if got := stringValueFromAny(merged["task_id"]); got != "task-new" {
		t.Fatalf("expected current task id, got %q", got)
	}
	if videoStageHasVideoForTask(merged, "task-new") {
		t.Fatalf("new queued task should not reuse an existing completed video")
	}
	if !videoStageHasVideoForTask(merged, "task-old") {
		t.Fatalf("old completed video should remain in the stage collection")
	}
	if _, exists := merged["content"]; exists {
		t.Fatalf("queued task without a matching video should not expose stale content")
	}
	stageStatus, _, _ := stageStatusFromVideoResponse(merged)
	if stageStatus != "processing" {
		t.Fatalf("expected merged stage to stay processing, got %q", stageStatus)
	}
}

func TestBuildAggregatedVideoResponseFiltersToRequestedTask(t *testing.T) {
	profile := &aiVideoProfile{Model: "video-model"}
	videos := []map[string]interface{}{
		{
			"task_id":    "task-old",
			"url":        "/api/v1/content/storage/video/old.mp4",
			"created_at": "2026-06-04T06:42:26Z",
		},
		{
			"task_id":    "task-new",
			"url":        "/api/v1/content/storage/video/new.mp4",
			"created_at": "2026-06-04T07:42:26Z",
		},
	}

	response := buildAggregatedVideoResponse("task-old", profile, map[string]interface{}{
		"task_id": "task-new",
		"status":  "processing",
		"videos":  videos,
	}, videos)

	items := normalizeVideoCollection(response)
	if len(items) != 1 {
		t.Fatalf("expected 1 task-specific video, got %d", len(items))
	}
	if got := stringValueFromAny(items[0]["task_id"]); got != "task-old" {
		t.Fatalf("expected task-old video, got %q", got)
	}
	content := mapValue(response["content"])
	if got := stringValueFromAny(content["video_url"]); got != "/api/v1/content/storage/video/old.mp4" {
		t.Fatalf("unexpected content video url: got %q", got)
	}
}

func TestResolveVolcengineDurationMode(t *testing.T) {
	profile := &aiVideoProfile{Duration: 15, DurationMode: "～15s"}

	if got := resolveVolcengineDurationMode(profile, map[string]interface{}{"duration": 6}); got != "～15s" {
		t.Fatalf("unexpected duration mode: got %q", got)
	}
	if got := resolveVolcengineDurationMode(profile, map[string]interface{}{"duration": 20}); got != "～30s" {
		t.Fatalf("unexpected duration mode: got %q", got)
	}
	if got := resolveVolcengineDurationMode(profile, map[string]interface{}{"duration_mode": "40~60s"}); got != "40～60s" {
		t.Fatalf("unexpected duration mode: got %q", got)
	}
}

func TestNormalizeVolcengineReferenceURLUsesPublicBaseForLocalhost(t *testing.T) {
	profile := &aiVideoProfile{PublicBaseURL: "https://assets.example.com/root/"}

	got, err := normalizeVolcengineReferenceURL(nil, profile, "http://127.0.0.1:8010/media/assets/image.png?x=1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "https://assets.example.com/root/media/assets/image.png?x=1"
	if got != want {
		t.Fatalf("unexpected normalized url: got %q want %q", got, want)
	}
}

func TestBuildVolcengineSubmitPayload(t *testing.T) {
	profile := &aiVideoProfile{
		RequestKey:      defaultVolcengineRequestKey,
		Ratio:           "9:16",
		DurationMode:    "～15s",
		Language:        "Chinese",
		EnableWatermark: false,
	}

	payload, err := buildVolcengineSubmitPayload(nil, profile, "test prompt", map[string]interface{}{
		"aspect_ratio": "16:9",
		"duration":     30,
	}, []string{"https://cdn.example.com/image.png"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := stringValueFromAny(payload["req_key"]); got != defaultVolcengineRequestKey {
		t.Fatalf("unexpected req_key: got %q", got)
	}
	if got := stringValueFromAny(payload["ratio"]); got != "16:9" {
		t.Fatalf("unexpected ratio: got %q", got)
	}
	if got := stringValueFromAny(payload["duration"]); got != "～30s" {
		t.Fatalf("unexpected duration: got %q", got)
	}
	if got := payload["enable_watermark"]; got != false {
		t.Fatalf("unexpected watermark setting: got %#v", got)
	}
}

func TestApplyVideoProviderSettingDefaultsPromotesLegacyGenericSetting(t *testing.T) {
	setting := &settingsdomain.VideoProviderSetting{
		ConfigKey:    settingsdomain.DefaultVideoProviderSettingKey,
		ProviderType: videoProviderTypeGeneric,
		APIURL:       "https://api.kegeai.top/v1/video/create",
		APIKey:       "legacy-key",
		ModelName:    "omni-flash",
	}

	applyVideoProviderSettingDefaults(setting)

	if setting.ProviderType != videoProviderTypeVolcengine {
		t.Fatalf("expected provider type %q, got %q", videoProviderTypeVolcengine, setting.ProviderType)
	}
	if setting.APIURL != defaultVolcengineAPIURL {
		t.Fatalf("expected volcengine api url, got %q", setting.APIURL)
	}
	if setting.RequestKey != defaultVolcengineRequestKey {
		t.Fatalf("expected volcengine request key, got %q", setting.RequestKey)
	}
	if setting.EnableWatermark {
		t.Fatalf("expected watermark disabled by default")
	}
}
