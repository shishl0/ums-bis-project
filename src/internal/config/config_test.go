package config

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

// writeEnv writes a .env file into a new temporary folder and returns its path.
func writeEnv(t *testing.T, text string) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return name
}

// unsetForTest removes variables for one test. t.Setenv puts the old values
// back when the test ends.
func unsetForTest(t *testing.T, keys ...string) {
	t.Helper()
	for _, key := range keys {
		t.Setenv(key, "")
		os.Unsetenv(key)
	}
}

func TestLoadEnvFileReadsTheFormatOfDockerCompose(t *testing.T) {
	want := map[string]string{
		"UMS_T_BOM":     "first line",
		"UMS_T_PLAIN":   "plain",
		"UMS_T_SPACES":  "with spaces",
		"UMS_T_DOUBLE":  "double # not a comment",
		"UMS_T_SINGLE":  "single",
		"UMS_T_EXPORT":  "exported",
		"UMS_T_COMMENT": "value",
		"UMS_T_HASH":    "pa#ss",
		"UMS_T_EMPTY":   "",
		"UMS_T_EQUALS":  "a=b",
		"UMS_T_QUOTE":   `"half`,
	}
	keys := []string{}
	for key := range want {
		keys = append(keys, key)
	}
	unsetForTest(t, keys...)
	name := writeEnv(t, "\ufeffUMS_T_BOM=first line\n"+
		"# a comment line\n"+
		"UMS_T_PLAIN=plain\n"+
		"\n"+
		"  UMS_T_SPACES = with spaces  \n"+
		`UMS_T_DOUBLE="double # not a comment"`+"\n"+
		"UMS_T_SINGLE='single'\n"+
		"export UMS_T_EXPORT=exported\n"+
		"UMS_T_COMMENT=value # a comment\n"+
		"UMS_T_HASH=pa#ss\n"+
		"UMS_T_EMPTY=\n"+
		"UMS_T_EQUALS=a=b\n"+
		`UMS_T_QUOTE="half`+"\n"+
		"a line without an equals sign\n"+
		"=a value without a key\n")
	if err := LoadEnvFile(name); err != nil {
		t.Fatal(err)
	}
	for key, value := range want {
		got, set := os.LookupEnv(key)
		if !set || got != value {
			t.Errorf("%s = %q (set: %v), want %q", key, got, set, value)
		}
	}
}

func TestLoadEnvFileKeepsTheEnvironment(t *testing.T) {
	t.Setenv("UMS_T_SET", "from the environment")
	t.Setenv("UMS_T_SET_EMPTY", "")
	name := writeEnv(t, "UMS_T_SET=from the file\nUMS_T_SET_EMPTY=from the file\n")
	if err := LoadEnvFile(name); err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv("UMS_T_SET"); got != "from the environment" {
		t.Errorf("UMS_T_SET = %q: the file must not override the environment", got)
	}
	if got := os.Getenv("UMS_T_SET_EMPTY"); got != "" {
		t.Errorf("UMS_T_SET_EMPTY = %q: a variable set to empty is still set", got)
	}
}

func TestLoadEnvFileWithoutAFile(t *testing.T) {
	if err := LoadEnvFile(filepath.Join(t.TempDir(), ".env")); err != nil {
		t.Fatalf("a missing .env must be fine, got %v", err)
	}
}

func TestEnvFileIsNextToGoMod(t *testing.T) {
	root := t.TempDir()
	inner := filepath.Join(root, "src", "internal", "api")
	if err := os.MkdirAll(inner, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(inner)
	got, err := filepath.EvalSymlinks(filepath.Dir(EnvFile()))
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	if got != want || filepath.Base(EnvFile()) != ".env" {
		t.Errorf("EnvFile() = %q, want .env in %q", EnvFile(), want)
	}
}

func TestLocalDatabaseURL(t *testing.T) {
	t.Setenv("DB_PASSWORD", "")
	if got := LocalDatabaseURL("project_ums"); got != "" {
		t.Errorf("without a password the address must be empty, got %q", got)
	}

	const password = "p@ss:w/rd?#%"
	t.Setenv("DB_PASSWORD", password)
	address := LocalDatabaseURL("project_ums_test")
	parsed, err := url.Parse(address)
	if err != nil {
		t.Fatalf("%q: %v", address, err)
	}
	gotPassword, _ := parsed.User.Password()
	if parsed.Scheme != "postgres" || parsed.User.Username() != "ums" || gotPassword != password ||
		parsed.Host != "127.0.0.1:5435" || parsed.Path != "/project_ums_test" ||
		parsed.Query().Get("sslmode") != "disable" {
		t.Errorf("LocalDatabaseURL gave %q", address)
	}
}
