package envfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	p := filepath.Join(t.TempDir(), ".env")
	os.WriteFile(p, []byte("# c\nMASCUT_T_A=one\nexport MASCUT_T_B=\"two\"\nMASCUT_T_EMPTY=\nMASCUT_T_SET=file\n"), 0o600)
	t.Setenv("MASCUT_T_SET", "shell")
	for _, k := range []string{"MASCUT_T_A", "MASCUT_T_B", "MASCUT_T_EMPTY"} {
		os.Unsetenv(k)
	}
	Load(p)
	if os.Getenv("MASCUT_T_A") != "one" || os.Getenv("MASCUT_T_B") != "two" {
		t.Fatal("values not loaded")
	}
	if _, ok := os.LookupEnv("MASCUT_T_EMPTY"); ok {
		t.Fatal("empty values should be skipped")
	}
	if os.Getenv("MASCUT_T_SET") != "shell" {
		t.Fatal("the environment should win over the file")
	}
}
