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

func TestSet(t *testing.T) {
	p := filepath.Join(t.TempDir(), "mascut", ".env")
	t.Setenv("MASCUT_T_K", "")
	if err := Set(p, "MASCUT_T_K", " one "); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(p, []byte("# note\nOTHER=x\nexport MASCUT_T_K=old\nMASCUT_T_K=older\n"), 0o644)
	if err := Set(p, "MASCUT_T_K", "new"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	if string(b) != "# note\nOTHER=x\nMASCUT_T_K=new\n" || os.Getenv("MASCUT_T_K") != "new" {
		t.Fatalf("file %q, env %q", b, os.Getenv("MASCUT_T_K"))
	}
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v: others could read the keys", fi.Mode())
	}
	if err := Set(p, "MASCUT_T_K", ""); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "# note\nOTHER=x\n" || os.Getenv("MASCUT_T_K") != "" {
		t.Fatalf("not removed: %q", b)
	}
	if Set(p, "MASCUT_T_K", "a\nEVIL=1") == nil {
		t.Fatal("a line break must be refused")
	}
}
