package factory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vega/ts-json-schema-generator-go/internal/config"
	"github.com/vega/ts-json-schema-generator-go/internal/testutil"
)

func TestCreateProgramFromGlob(t *testing.T) {
	cfg := config.Default()
	cfg.SkipTypeCheck = true
	cfg.Path = filepath.Join(testutil.RepoRoot(t), "test", "valid-data", "type-union", "*.ts")

	program, checker, release, err := CreateProgram(cfg)
	if err != nil {
		t.Fatalf("CreateProgram: %v", err)
	}
	defer release()

	if checker == nil {
		t.Fatal("expected a type checker")
	}
	// The *.ts glob matches index.test.ts and main.ts, like globSync upstream.
	fileNames := program.CommandLine().FileNames()
	if len(fileNames) != 2 || !strings.HasSuffix(fileNames[1], "test/valid-data/type-union/main.ts") {
		t.Fatalf("unexpected root files: %v", fileNames)
	}
}

func TestCreateProgramTypeCheck(t *testing.T) {
	cfg := config.Default()
	cfg.Path = filepath.Join(testutil.RepoRoot(t), "test", "valid-data", "type-union", "main.ts")

	program, _, release, err := CreateProgram(cfg)
	if err != nil {
		t.Fatalf("CreateProgram with type check: %v", err)
	}
	defer release()

	if len(program.CommandLine().FileNames()) != 1 {
		t.Fatalf("unexpected root files: %v", program.CommandLine().FileNames())
	}
}

func TestCreateProgramDoubleStarGlob(t *testing.T) {
	cfg := config.Default()
	cfg.SkipTypeCheck = true
	cfg.Path = filepath.Join(testutil.RepoRoot(t), "test", "valid-data", "multiple-roots1", "**", "*.ts")

	program, _, release, err := CreateProgram(cfg)
	if err != nil {
		t.Fatalf("CreateProgram: %v", err)
	}
	defer release()

	if len(program.CommandLine().FileNames()) == 0 {
		t.Fatal("expected root files from ** glob")
	}
}

func TestCreateProgramNoInputFiles(t *testing.T) {
	cfg := config.Default()
	cfg.Path = filepath.Join(testutil.RepoRoot(t), "test", "valid-data", "type-union", "*.does-not-exist")

	_, _, release, err := CreateProgram(cfg)
	defer release()
	if err == nil || !strings.Contains(err.Error(), "no input files") {
		t.Fatalf("expected 'no input files' error, got %v", err)
	}
}

func TestCreateProgramFromTsconfig(t *testing.T) {
	cfg := config.Default()
	cfg.SkipTypeCheck = true
	cfg.Tsconfig = filepath.Join(testutil.RepoRoot(t), "test", "config", "tsconfig-support", "tsconfig.json")

	program, _, release, err := CreateProgram(cfg)
	if err != nil {
		t.Fatalf("CreateProgram: %v", err)
	}
	defer release()

	if len(program.CommandLine().FileNames()) == 0 {
		t.Fatal("expected root files from tsconfig")
	}
}

func TestCreateProgramTypeCheckErrorLocation(t *testing.T) {
	file := filepath.Join(t.TempDir(), "main.ts")
	// "é" is two bytes in UTF-8 but one UTF-16 code unit; tsc counts columns
	// in UTF-16 code units.
	source := "export interface Config {\n" +
		"  thing?: NoSuchType;\n" +
		"}\n" +
		"export const label = \"é\"; export const n: number = label;\n"
	if err := os.WriteFile(file, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Path = file

	_, _, release, err := CreateProgram(cfg)
	defer release()
	if err == nil {
		t.Fatal("expected a type check error")
	}
	for _, want := range []string{"main.ts(2,11): TS", "main.ts(4,40): TS2322: "} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not contain %q:\n%v", want, err)
		}
	}
}
