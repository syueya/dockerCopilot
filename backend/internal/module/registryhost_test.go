package module

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/onlyLTY/dockerCopilot/internal/settingstore"
)

func setupHubURLs(t *testing.T, urls []string) {
	t.Helper()
	t.Setenv("APP_SETTINGS_PATH", filepath.Join(t.TempDir(), "appSettings.json"))
	if _, err := settingstore.SetHubURLs(urls); err != nil {
		t.Fatal(err)
	}
}

// 清空加速源后，更新检查必须与拉取一致地走官方 registry，而不是继续探测加速源。
func TestRegistryHostsForImageDirectWhenHubURLsEmpty(t *testing.T) {
	setupHubURLs(t, nil)

	hosts := RegistryHostsForImage("nginx")
	if len(hosts) != 1 || hosts[0] != DefaultRegistryHost {
		t.Fatalf("hosts = %v, want [%s]", hosts, DefaultRegistryHost)
	}
	if DefaultRegistryHost != "registry-1.docker.io" {
		t.Fatalf("DefaultRegistryHost = %q, want registry-1.docker.io", DefaultRegistryHost)
	}

	addr, err := GetRegistryAddressWithContext(context.Background(), "nginx")
	if err != nil {
		t.Fatal(err)
	}
	if addr != DefaultRegistryHost {
		t.Fatalf("GetRegistryAddress = %q, want %q", addr, DefaultRegistryHost)
	}
}

// 配置加速源后，顺序必须与拉取侧一致：加速源按配置顺序在前，官方始终最后。
func TestRegistryHostsForImageOrderMatchesPull(t *testing.T) {
	setupHubURLs(t, []string{"docker.m.daocloud.io", "docker.1ms.run"})

	hosts := RegistryHostsForImage("nginx")
	want := []string{"docker.m.daocloud.io", "docker.1ms.run", DefaultRegistryHost}
	if len(hosts) != len(want) {
		t.Fatalf("hosts = %v, want %v", hosts, want)
	}
	for i := range want {
		if hosts[i] != want[i] {
			t.Fatalf("hosts[%d] = %q, want %q (full=%v)", i, hosts[i], want[i], hosts)
		}
	}
}

// 非 docker.io 镜像不改写，和 ResolvePullCandidates 保持一致。
func TestRegistryHostsForImagePrivateUnchanged(t *testing.T) {
	setupHubURLs(t, []string{"docker.m.daocloud.io"})

	hosts := RegistryHostsForImage("ghcr.io/foo/bar")
	if len(hosts) != 1 || hosts[0] != "ghcr.io" {
		t.Fatalf("hosts = %v, want [ghcr.io]", hosts)
	}
}

// 索引主机不是 registry v2 端点，不应出现在候选中；用户误填也要跳过。
func TestRegistryHostCandidatesSkipsIndexHost(t *testing.T) {
	setupHubURLs(t, []string{"index.docker.io", "docker.io", "docker.m.daocloud.io", "DOCKER.M.DAOCLOUD.IO"})

	hosts := RegistryHostCandidates()
	want := []string{"docker.m.daocloud.io", DefaultRegistryHost}
	if len(hosts) != len(want) {
		t.Fatalf("hosts = %v, want %v", hosts, want)
	}
	for i := range want {
		if hosts[i] != want[i] {
			t.Fatalf("hosts = %v, want %v", hosts, want)
		}
	}
}

// 单次检查内取令牌与取 manifest 必须命中同一主机，否则 token 不匹配。
func TestWithRegistryHostPinsHost(t *testing.T) {
	setupHubURLs(t, []string{"docker.m.daocloud.io"})

	ctx := WithRegistryHost(context.Background(), "docker.1ms.run")
	addr, err := GetRegistryAddressWithContext(ctx, "nginx")
	if err != nil {
		t.Fatal(err)
	}
	if addr != "docker.1ms.run" {
		t.Fatalf("pinned address = %q, want docker.1ms.run", addr)
	}

	// 未绑定 ctx 时回到候选首位
	addr, err = GetRegistryAddressWithContext(context.Background(), "nginx")
	if err != nil {
		t.Fatal(err)
	}
	if addr != "docker.m.daocloud.io" {
		t.Fatalf("unpinned address = %q, want docker.m.daocloud.io", addr)
	}
}
