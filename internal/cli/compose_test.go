package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/menghongfei/1panel-cli/internal/config"
)

func TestComposeHelpIncludesCommands(t *testing.T) {
	cmd := NewRootCommand(t.TempDir(), "test")
	cmd.SetArgs([]string{"compose", "--help"})
	out := &bytes.Buffer{}
	cmd.SetOut(out)
	cmd.SetErr(out)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	text := out.String()
	for _, want := range []string{"create", "test", "update", "up", "start", "restart", "stop", "down", "delete", "list", "env"} {
		if !strings.Contains(text, want) {
			t.Fatalf("help missing %q: %s", want, text)
		}
	}
}

func TestComposeCommandRequiresAuth(t *testing.T) {
	cmd := NewRootCommand(t.TempDir(), "test")
	cmd.SetArgs([]string{"compose", "list"})
	out := &bytes.Buffer{}
	cmd.SetOut(out)
	cmd.SetErr(out)
	if err := cmd.Execute(); err == nil {
		t.Fatal("Execute() error = nil, want error")
	}
}

func TestRootHelpWorksWithShortFlag(t *testing.T) {
	cmd := NewRootCommand(t.TempDir(), "test")
	cmd.SetArgs([]string{"-h"})
	out := &bytes.Buffer{}
	cmd.SetOut(out)
	cmd.SetErr(out)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got := out.String(); !strings.Contains(got, "auth") || !strings.Contains(got, "status") || !strings.Contains(got, "compose") {
		t.Fatalf("help output = %s", got)
	}
}

func TestComposeTestReadsFile(t *testing.T) {
	dir := t.TempDir()
	if err := config.Save(dir, config.Config{Address: "http://127.0.0.1", Token: "token"}); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	// 这里只验证命令参数结构可被 Cobra 接受；真实 API 调用由 panel 包测试和集成验证覆盖。
	cmd := NewRootCommand(dir, "test")
	cmd.SetArgs([]string{"compose", "test", "--help"})
	out := &bytes.Buffer{}
	cmd.SetOut(out)
	cmd.SetErr(out)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got := out.String(); !strings.Contains(got, "--file") {
		t.Fatalf("help output = %s", got)
	}
}
