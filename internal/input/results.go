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
	return collect(files)
}

// collect groups the runs of the files by task and checks the agent and the version.
func collect(files []File) (Results, error) {
	var res Results
	byID := make(map[string]*Task)
	agents := newNames("agent")
	versions := newNames("version")
	for i, file := range files {
		info := FileInfo{Name: file.Name, Format: file.Format, Runs: len(file.Runs)}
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
			if file.SameContent(earlier) {
				res.Warnings = append(res.Warnings, fmt.Sprintf("%s and %s have the same content. agentab counts them as different runs. "+
					"If they are one execution, give the file one time", earlier.Name, file.Name))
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
	for _, task := range byID {
		res.Tasks = append(res.Tasks, *task)
	}
	sort.Slice(res.Tasks, func(i, j int) bool { return res.Tasks[i].ID < res.Tasks[j].ID })
	return res, nil
}

// names collects the different values of the field "agent" or "version", with
// the first file that has each value.
type names struct {
	field  string
	values []string
	files  map[string]string
}

func newNames(field string) *names {
	return &names{field: field, files: make(map[string]string)}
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
	return "", fmt.Errorf("the files have more than one %s: %s. These files must be the results of one %s",
		n.field, list, n.field)
}
