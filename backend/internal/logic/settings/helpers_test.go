package settings

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/onlyLTY/dockerCopilot/internal/settingstore"
)

// 用户主动清空加速源后，快照必须是 []，不能是 null：前端把 null 当成「字段缺失」
// 而回退到默认加速源，会让清空看起来没生效。
func TestSnapshotAppSettingsKeepsEmptyHubURLsAsArray(t *testing.T) {
	t.Setenv("APP_SETTINGS_PATH", filepath.Join(t.TempDir(), "appSettings.json"))
	if _, err := settingstore.SetHubURLs(nil); err != nil {
		t.Fatal(err)
	}

	content, err := json.Marshal(SnapshotAppSettings())
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		HubURLs []string `json:"hubUrls"`
	}
	if err := json.Unmarshal(content, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.HubURLs == nil {
		t.Fatalf("hubUrls serialized as null, want []: %s", content)
	}
	if len(decoded.HubURLs) != 0 {
		t.Fatalf("hubUrls after clearing = %v, want empty", decoded.HubURLs)
	}
}
