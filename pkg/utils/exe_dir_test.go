package utils

import (
	"path/filepath"
	"testing"
)

// TestGetExeDirRepeatable 锁定回归：GetExeDir 曾经每次调用都重新注册
// -dir flag，第二次调用会 panic（"flag redefined"）。
func TestGetExeDirRepeatable(t *testing.T) {
	first, err := GetExeDir()
	if err != nil {
		t.Fatalf("first call: %v", err)
	}
	for i := 0; i < 3; i++ {
		again, err := GetExeDir()
		if err != nil {
			t.Fatalf("call %d: %v", i+2, err)
		}
		if again != first {
			t.Fatalf("call %d returned %q, want %q", i+2, again, first)
		}
	}
}

// TestDataDirFlagIsHonored -dir 指定的目录应该被真正使用，而不是只看参数是否存在。
func TestDataDirFlagIsHonored(t *testing.T) {
	dir := t.TempDir()
	old := *dataDir
	*dataDir = dir
	t.Cleanup(func() { *dataDir = old })

	got, err := GetExeDir()
	if err != nil {
		t.Fatal(err)
	}
	want, _ := filepath.Abs(dir)
	if got != want {
		t.Errorf("GetExeDir() = %q, want the -dir value %q", got, want)
	}
}
