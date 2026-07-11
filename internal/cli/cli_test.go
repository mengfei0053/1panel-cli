package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestAuthPromptsForAddressAndTokenThenSavesConfig(t *testing.T) {
	dir := t.TempDir()
	cmd := NewRootCommand(dir, "test")
	cmd.SetArgs([]string{"auth"})
	cmd.SetIn(strings.NewReader("https://panel.example.com\nsecret-token\n"))
	out := &bytes.Buffer{}
	cmd.SetOut(out)
	cmd.SetErr(out)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	text := out.String()
	if !strings.Contains(text, "请输入 1Panel 地址") {
		t.Fatalf("auth output missing address prompt: %q", text)
	}
	if !strings.Contains(text, "请输入 1Panel API Token") {
		t.Fatalf("auth output missing token prompt: %q", text)
	}
	if !strings.Contains(text, "认证信息已保存") {
		t.Fatalf("auth output missing saved message: %q", text)
	}
}

func TestVersionFlagsPrintVersion(t *testing.T) {
	for _, args := range [][]string{{"--version"}, {"-v"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			cmd := NewRootCommand(t.TempDir(), "v1.2.3")
			cmd.SetArgs(args)
			out := &bytes.Buffer{}
			cmd.SetOut(out)
			cmd.SetErr(out)

			if err := cmd.Execute(); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			if got, want := out.String(), "1panel-cli v1.2.3\n"; got != want {
				t.Fatalf("version output = %q, want %q", got, want)
			}
		})
	}
}

func TestStatusReportsNotLoggedInWhenConfigMissing(t *testing.T) {
	cmd := NewRootCommand(t.TempDir(), "test")
	cmd.SetArgs([]string{"status"})
	out := &bytes.Buffer{}
	cmd.SetOut(out)
	cmd.SetErr(out)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got := out.String(); !strings.Contains(got, "未登录") {
		t.Fatalf("status output = %q, want 未登录", got)
	}
}

func TestStatusReportsCurrentLoginState(t *testing.T) {
	dir := t.TempDir()
	auth := NewRootCommand(dir, "test")
	auth.SetArgs([]string{"auth"})
	auth.SetIn(strings.NewReader("https://panel.example.com\nsecret-token\n"))
	auth.SetOut(&bytes.Buffer{})
	if err := auth.Execute(); err != nil {
		t.Fatalf("auth Execute() error = %v", err)
	}

	cmd := NewRootCommand(dir, "test")
	cmd.SetArgs([]string{"status"})
	out := &bytes.Buffer{}
	cmd.SetOut(out)
	cmd.SetErr(out)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("status Execute() error = %v", err)
	}
	got := out.String()
	if !strings.Contains(got, "已登录") {
		t.Fatalf("status output = %q, want 已登录", got)
	}
	if !strings.Contains(got, "https://panel.example.com") {
		t.Fatalf("status output = %q, want address", got)
	}
}
