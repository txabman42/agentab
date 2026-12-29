package input

import (
	"errors"
	"fmt"
	"os"
	"sort"
)

// Results are the runs of one version from one or more files, grouped by task.
type Results struct {
	// Files has one entry for each file, in the order that the user gave.
	Files []FileInfo
	// Tasks are the tasks of all files, in the order of their identifiers.
	Tasks []Task
	// Agent is the name of the agent in the files, or "" if no file gives one.
	Agent string
	// Version is the version in the files, or "" if no file gives one.
	Version string
	// Warnings are facts that can make the result wrong and that the user must see.
	Warnings []string
	// Eval is the name of the eval, Model the name of the model, and Scorer the
	// name of the scorer, if the files are files of a runner that gives them.
	Eval, Model, Scorer string

	// sources are the files as they were read, and infos are the facts of the file
	// system about them. Common uses them.
	sources []File
	infos   []os.FileInfo
}

// Overlap says what the results of two sides of a comparison have in common
// that they must not have: the two sides must be different runs.
type Overlap struct {
	// Files are the files that are the same file for the two sides: the name in
	// the first side and the name in the second side.
	Files [][2]string
	// Runs is the number of runs that the two sides have with the same identifier
	// of the runner. Such a run is one execution that is given two times.
	Runs int
	// Copies are the pairs of different files with the same runs and the same
	// results in the same order. One can be a copy of the other.
	Copies [][2]string
}

// Any reports if the two sides have something in common.
func (o Overlap) Any() bool {
	return len(o.Files) > 0 || o.Runs > 0 || len(o.Copies) > 0
}

// Same reports if the two sides have the same file or the same run. A copy does not
// count: two different runs with no noise have the same content.
func (o Overlap) Same() bool {
	return len(o.Files) > 0 || o.Runs > 0
}

// Common finds the files and the runs that are in a and also in b.
// The results must come from ReadFiles.
func Common(a, b Results) Overlap {
	var out Overlap
	ids := make(map[string]bool)
	for _, file := range a.sources {
		for _, id := range file.RunIDs {
			ids[id] = true
		}
	}
	for j, other := range b.sources {
		for _, id := range other.RunIDs {
			if ids[id] {
				out.Runs++
			}
		}
		for i, file := range a.sources {
			switch {
			case os.SameFile(a.infos[i], b.infos[j]):
				out.Files = append(out.Files, [2]string{file.Name, other.Name})
			case file.SameRuns(other):
				out.Copies = append(out.Copies, [2]string{file.Name, other.Name})
			}
		}
	}
	return out
}

// FileInfo counts the runs of one file.
type FileInfo struct {
	Name   string
	Format string
	Runs   int // all runs, lost runs included
	Lost   int // runs with no score, absent runs included
	Absent int // lost runs that are not in the file
}

// Task has the runs of one task from all files.
type Task struct {
	// ID is the identifier of the task.
	ID string
	// Scores are the scores of the runs that have a score, in the order of the files.
	Scores []float64
	// Lost is the number of runs with no score, absent runs included.
	Lost int
	// Absent is the number of lost runs that are not in their file.
	Absent int
	// Files is the number of files that have a run of the task.
	Files int
}

// ReadFiles reads the result files of one version and groups the runs by task.
// Each file is one or more runs of each task.
//
// It is an error to give the same file two times, and to give files that name
// more than one version or more than one agent.
func ReadFiles(names []string) (Results, error) {
	if len(names) == 0 {
		return Results{}, errors.New("no file was given")
	}
	files := make([]File, 0, len(names))
	infos := make([]os.FileInfo, 0, len(names))
	for _, name := range names {
		info, err := os.Stat(name)
		if err != nil {
			return Results{}, fmt.Errorf("%s: cannot open the file: %w", name, errors.Unwrap(err))
		}
		for _, earlier := range infos {
			if os.SameFile(earlier, info) {
				return Results{}, fmt.Errorf("%s: the file is given two times. Give each file one time", name)
			}
		}
		file, err := ReadFile(name)
		if err != nil {
			return Results{}, err
		}
		files = append(files, file)
		infos = append(infos, info)
	}
	res, err := collect(files)
	if err != nil {
		return Results{}, err
	}
	res.sources, res.infos = files, infos
	return res, nil
}

// collect groups the runs of the files by task and checks the agent and the version.
func collect(files []File) (Results, error) {
	var res Results
	byID := make(map[string]*Task)
	agents := newNames("agent", "These files must be the results of one agent")
	versions := newNames("version", "These files must be the results of one version")
	evals := newNames("eval", "These files must be the results of one eval")
	models := newNames("model", "The model is a part of the version, so these files are the results of more than one version")
	scorers := newNames("scorer", "The scores of different scorers are not the same measurement, so these files cannot be used together")
	runFile := make(map[string]string) // the first file that has each identifier of a run
	for i, file := range files {
		info := FileInfo{Name: file.Name, Format: file.Format, Runs: len(file.Runs)}
		evals.add(file.Eval, file.Name)
		models.add(file.Model, file.Name)
		scorers.add(file.Scorer, file.Name)
		same := make(map[string]int) // for each earlier file, the number of runs that are also in this file
		for _, id := range file.RunIDs {
			if earlier, ok := runFile[id]; !ok {
				runFile[id] = file.Name
			} else if earlier != file.Name {
				same[earlier]++
			}
		}
		for _, earlier := range files[:i] {
			if n := same[earlier.Name]; n > 0 {
				what := fmt.Sprintf("%d runs", n)
				if n == 1 {
					what = "1 run"
				}
				return Results{}, fmt.Errorf("%s and %s have runs that are the same (%s with the same identifier of the runner). "+
					"agentab would count them two times. This occurs when one log is the retry of the other, or a copy of it. "+
					"Give only the log of the retry, which has all runs", earlier.Name, file.Name, what)
			}
		}
		inFile := make(map[string]bool)
		for _, run := range file.Runs {
			task := byID[run.Task]
			if task == nil {
				task = &Task{ID: run.Task}
				byID[run.Task] = task
			}
			if !inFile[run.Task] {
				inFile[run.Task] = true
				task.Files++
			}
			agents.add(run.Agent, file.Name)
			versions.add(run.Version, file.Name)
			switch {
			case run.Absent:
				task.Lost++
				task.Absent++
				info.Lost++
				info.Absent++
			case run.Lost:
				task.Lost++
				info.Lost++
			default:
				task.Scores = append(task.Scores, run.Score)
			}
		}
		res.Files = append(res.Files, info)
		for _, note := range file.Notes {
			res.Warnings = append(res.Warnings, file.Name+": "+note)
		}
		for _, earlier := range files[:i] {
			if file.SameRuns(earlier) {
				res.Warnings = append(res.Warnings, fmt.Sprintf("%s and %s have the same runs with the same results, in the same order. "+
					"agentab counts them as different runs. If one file is a copy of the other, give it one time", earlier.Name, file.Name))
			}
		}
	}
	var err error
	if res.Agent, err = agents.one(); err != nil {
		return Results{}, err
	}
	if res.Version, err = versions.one(); err != nil {
		return Results{}, err
	}
	if res.Eval, err = evals.one(); err != nil {
		return Results{}, err
	}
	if res.Model, err = models.one(); err != nil {
		return Results{}, err
	}
	if res.Scorer, err = scorers.one(); err != nil {
		return Results{}, err
	}
	for _, task := range byID {
		res.Tasks = append(res.Tasks, *task)
	}
	sort.Slice(res.Tasks, func(i, j int) bool { return res.Tasks[i].ID < res.Tasks[j].ID })
	return res, nil
}

// names collects the different values of one field, for example "version", with
// the first file that has each value.
type names struct {
	field  string
	why    string // the sentence that says why more than one value is an error
	values []string
	files  map[string]string
}

func newNames(field, why string) *names {
	return &names{field: field, why: why, files: make(map[string]string)}
}

func (n *names) add(value, file string) {
	if value == "" {
		return
	}
	if _, ok := n.files[value]; !ok {
		n.files[value] = file
		n.values = append(n.values, value)
	}
}

// one returns the value, or "" if there is none. More than one value is an error.
func (n *names) one() (string, error) {
	switch len(n.values) {
	case 0:
		return "", nil
	case 1:
		return n.values[0], nil
	}
	list := ""
	for i, value := range n.values {
		if i > 0 {
			list += ", "
		}
		list += fmt.Sprintf("%q (%s)", value, n.files[value])
	}
	return "", fmt.Errorf("the files have more than one %s: %s. %s", n.field, list, n.why)
}
