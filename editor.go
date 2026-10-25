package main

import (
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type editorResult struct {
	noteText string
	err      error
}

func (application *appModel) openExternalEditor() tea.Cmd {
	var editor string = strings.TrimSpace(os.Getenv("EDITOR"))

	if editor == "" {
		application.setStatusMessage("Set $EDITOR to edit the note externally. Enter edits it here.", true)
		return nil
	}

	var file *os.File
	var err error
	file, err = os.CreateTemp("", "termood-note-*.txt")

	if err != nil {
		application.setStatusMessage("Could not create editor file: "+err.Error(), true)
		return nil
	}

	var path string = file.Name()
	var writeErr error
	_, writeErr = file.WriteString(application.form.noteText)
	var closeErr error = file.Close()

	if writeErr != nil || closeErr != nil {
		os.Remove(path)
		application.setStatusMessage("Could not prepare editor file", true)
		return nil
	}

	// EDITOR is a user supplied command, allowing flags like "vim -f".
	// The temporary filename is passed separately.
	var command *exec.Cmd = exec.Command("sh", "-c", "exec "+editor+` "$@"`, "termood-editor", path)
	return tea.ExecProcess(command, func(err error) tea.Msg {
		defer os.Remove(path)

		if err != nil {
			return editorResult{err: err}
		}

		var data []byte
		data, err = os.ReadFile(path)
		return editorResult{noteText: string(data), err: err}
	})
}
