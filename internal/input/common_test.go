package input

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// copyLog copies a log of the real runner from testdata/inspect to a new folder
// and returns the path of the copy.
func copyLog(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "inspect", name))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func mustRead(t *testing.T, names ...string) Results {
	t.Helper()
	res, err := ReadFiles(names)
	if err != nil {
		t.Fatalf("ReadFiles(%v): %v", names, err)
	}
	return res
}

func TestReadFilesGivesTheEvalTheModelAndTheScorer(t *testing.T) {
	dir := filepath.Join("testdata", "inspect")
	got := mustRead(t, filepath.Join(dir, "execution-1.json"), filepath.Join(dir, "execution-2.json"))
	// The values in the log of the runner (eval.task, eval.model, and the name of the
	// scorer in results.scores), read from the file with a JSON tool.
	if got.Eval != "probe" || got.Scorer != "match" || got.Model != "mockllm/model" {
		t.Errorf("Eval = %q, Scorer = %q, Model = %q, want probe, match, mockllm/model", got.Eval, got.Scorer, got.Model)
	}
	plain := writeFile(t, "run.jsonl", `{"task": "a", "score": 1}`+"\n")
	if got := mustRead(t, plain); got.Eval != "" || got.Scorer != "" || got.Model != "" {
		t.Errorf("a plain file: Eval = %q, Scorer = %q, Model = %q, want none", got.Eval, got.Scorer, got.Model)
	}
}

func TestCommon(t *testing.T) {
	dir := filepath.Join("testdata", "inspect")
	line := func(task, score string) string { return `{"task": "` + task + `", "score": ` + score + "}\n" }

	t.Run("different files with different runs have nothing in common", func(t *testing.T) {
		a := mustRead(t, filepath.Join(dir, "execution-1.json"))
		b := mustRead(t, filepath.Join(dir, "execution-2.json"))
		if got := Common(a, b); got.Any() {
			t.Errorf("Common = %+v, want nothing", got)
		}
	})
	t.Run("the same file for the two sides", func(t *testing.T) {
		paths := writeFiles(t, []string{"a.jsonl", "b.jsonl"}, map[string]string{
			"a.jsonl": line("t1", "1") + line("t2", "0"),
			"b.jsonl": line("t1", "0") + line("t2", "0"),
		})
		a := mustRead(t, paths[0], paths[1])
		b := mustRead(t, paths[1])
		got := Common(a, b)
		if len(got.Files) != 1 || got.Files[0] != [2]string{paths[1], paths[1]} {
			t.Errorf("Files = %v, want one pair with %s", got.Files, paths[1])
		}
	})
	t.Run("the same file by a second name (a link)", func(t *testing.T) {
		path := writeFile(t, "a.jsonl", line("t1", "1"))
		link := filepath.Join(filepath.Dir(path), "link.jsonl")
		if err := os.Link(path, link); err != nil {
			t.Skipf("cannot make a link: %v", err)
		}
		got := Common(mustRead(t, path), mustRead(t, link))
		if len(got.Files) != 1 {
			t.Errorf("Files = %v, want one pair", got.Files)
		}
	})
	t.Run("a copy of a log of the runner has the same runs", func(t *testing.T) {
		a := mustRead(t, filepath.Join(dir, "execution-1.json"))
		b := mustRead(t, copyLog(t, "execution-1.json"))
		got := Common(a, b)
		// execution-1.json has 4 runs, each with an identifier of the runner.
		if got.Runs != 4 || len(got.Files) != 0 {
			t.Errorf("Common = %+v, want 4 runs with the same identifier and no same file", got)
		}
	})
	t.Run("a log and its retry have runs that are the same", func(t *testing.T) {
		a := mustRead(t, filepath.Join(dir, "retry-1.json"))
		b := mustRead(t, filepath.Join(dir, "retry-2.json"))
		if got := Common(a, b); got.Runs == 0 {
			t.Errorf("Common = %+v, want runs with the same identifier", got)
		}
	})
	t.Run("a copy of a plain file", func(t *testing.T) {
		content := line("t1", "1") + line("t2", "0") + line("t3", "0.5")
		a := mustRead(t, writeFile(t, "a.jsonl", content))
		b := mustRead(t, writeFile(t, "b.jsonl", content))
		got := Common(a, b)
		if len(got.Copies) != 1 || len(got.Files) != 0 || got.Runs != 0 {
			t.Errorf("Common = %+v, want one pair of files with the same content", got)
		}
	})
	// A copy of the runs of the baseline with the label of the candidate is still a copy.
	t.Run("a copy of a plain file with a different version", func(t *testing.T) {
		labelled := func(version string) string {
			out := ""
			for _, run := range [][2]string{{"t1", "1"}, {"t2", "0"}, {"t3", "0.5"}} {
				out += fmt.Sprintf(`{"task": %q, "score": %s, "version": %q, "agent": %q}`+"\n", run[0], run[1], version, "agent of "+version)
			}
			return out
		}
		a := mustRead(t, writeFile(t, "a.jsonl", labelled("v1")))
		b := mustRead(t, writeFile(t, "b.jsonl", labelled("v2")))
		if got := Common(a, b); len(got.Copies) != 1 {
			t.Errorf("Common = %+v, want one pair of files with the same runs", got)
		}
	})
	t.Run("the same tasks with a different score are not a copy", func(t *testing.T) {
		a := mustRead(t, writeFile(t, "a.jsonl", line("t1", "1")+line("t2", "0")))
		b := mustRead(t, writeFile(t, "b.jsonl", line("t1", "1")+line("t2", "1")))
		if got := Common(a, b); got.Any() {
			t.Errorf("Common = %+v, want nothing in common", got)
		}
	})
}
