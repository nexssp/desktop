package desktop

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestPickerResultJSONIsGeneric(t *testing.T) {
	data, err := json.Marshal(FileSelection{Path: `C:\Users\Example\report.txt`})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(data), `{"path":"C:\\Users\\Example\\report.txt"}`; got != want {
		t.Fatalf("serialized selection = %s, want %s", got, want)
	}
	folders, err := json.Marshal(FoldersSelection{Paths: []string{}})
	if err != nil || string(folders) != `{"paths":[]}` {
		t.Fatalf("serialized empty multi-selection = %s, %v", folders, err)
	}
}

func TestIsDialogCancellation(t *testing.T) {
	failure := errors.New("dialog failed")
	for _, test := range []struct {
		name string
		hr   uintptr
		err  error
		want bool
	}{
		{"cancel", dialogCanceledHRESULT, failure, true},
		{"other failure", 0x80004005, failure, false},
		{"successful show", 0, nil, false},
		{"cancel code without failure", dialogCanceledHRESULT, nil, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := IsDialogCancellation(test.hr, test.err); got != test.want {
				t.Fatalf("IsDialogCancellation() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestValidateFilePath(t *testing.T) {
	if _, err := ValidateFilePath(""); err == nil {
		t.Fatal("empty successful result was accepted")
	}
	if got, err := ValidateFilePath("selected.txt"); err != nil || got != "selected.txt" {
		t.Fatalf("ValidateFilePath() = %q, %v", got, err)
	}
}

func TestFoldersSelectionFallback(t *testing.T) {
	selectionErr := errors.New("selection unavailable")
	currentFolderErr := errors.New("current folder unavailable")
	for _, test := range []struct {
		name                string
		selectionErr        error
		returnCurrentFolder bool
		currentFolderPath   string
		currentFolderErr    error
		wantPaths           []string
		wantErr             error
		wantErrText         string
		wantSelectionErr    error
		wantCurrentFolder   bool
	}{
		{
			name:         "default preserves selection error",
			selectionErr: selectionErr,
			wantPaths:    []string{},
			wantErr:      selectionErr,
		},
		{
			name:        "default rejects empty selection",
			wantPaths:   []string{},
			wantErrText: "native dialog returned no selected items",
		},
		{
			name:                "opt in returns current folder after selection error",
			selectionErr:        selectionErr,
			returnCurrentFolder: true,
			currentFolderPath:   `C:\Users\Example`,
			wantPaths:           []string{`C:\Users\Example`},
			wantCurrentFolder:   true,
		},
		{
			name:                "opt in returns current folder after empty selection",
			returnCurrentFolder: true,
			currentFolderPath:   `C:\Users\Example`,
			wantPaths:           []string{`C:\Users\Example`},
			wantCurrentFolder:   true,
		},
		{
			name:                "empty current folder is rejected",
			returnCurrentFolder: true,
			wantPaths:           []string{},
			wantErrText:         "native file dialog succeeded without a selected path",
			wantCurrentFolder:   true,
		},
		{
			name:                "current folder error preserves selection error",
			selectionErr:        selectionErr,
			returnCurrentFolder: true,
			currentFolderErr:    currentFolderErr,
			wantPaths:           []string{},
			wantErr:             currentFolderErr,
			wantSelectionErr:    selectionErr,
			wantCurrentFolder:   true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			currentFolderCalled := false
			gotPaths, gotErr := foldersSelectionFallback(test.selectionErr, test.returnCurrentFolder, func() (string, error) {
				currentFolderCalled = true
				return test.currentFolderPath, test.currentFolderErr
			})
			if gotPaths == nil || len(gotPaths) != len(test.wantPaths) {
				t.Fatalf("foldersSelectionFallback() paths = %q, want %q", gotPaths, test.wantPaths)
			}
			for index := range gotPaths {
				if gotPaths[index] != test.wantPaths[index] {
					t.Fatalf("foldersSelectionFallback() paths = %q, want %q", gotPaths, test.wantPaths)
				}
			}
			if test.wantErr != nil && !errors.Is(gotErr, test.wantErr) {
				t.Fatalf("foldersSelectionFallback() error = %v, want %v", gotErr, test.wantErr)
			}
			if test.wantSelectionErr != nil && !errors.Is(gotErr, test.wantSelectionErr) {
				t.Fatalf("foldersSelectionFallback() error = %v, want selection error %v", gotErr, test.wantSelectionErr)
			}
			if test.wantErrText != "" && (gotErr == nil || gotErr.Error() != test.wantErrText) {
				t.Fatalf("foldersSelectionFallback() error = %v, want %q", gotErr, test.wantErrText)
			}
			if test.wantErr == nil && test.wantSelectionErr == nil && test.wantErrText == "" && gotErr != nil {
				t.Fatalf("foldersSelectionFallback() error = %v, want nil", gotErr)
			}
			if currentFolderCalled != test.wantCurrentFolder {
				t.Fatalf("current-folder lookup called = %t, want %t", currentFolderCalled, test.wantCurrentFolder)
			}
		})
	}
}

func TestFolderSelectionFallback(t *testing.T) {
	selectionErr := errors.New("selection unavailable")
	currentFolderErr := errors.New("current folder unavailable")
	for _, test := range []struct {
		name                string
		selectionErr        error
		returnCurrentFolder bool
		currentFolderPath   string
		currentFolderErr    error
		wantPath            string
		wantErr             error
		wantErrText         string
		wantSelectionErr    error
		wantCurrentFolder   bool
	}{
		{
			name:         "default preserves selection error",
			selectionErr: selectionErr,
			wantErr:      selectionErr,
		},
		{
			name:        "default rejects missing selection",
			wantErrText: "native dialog returned no selected item",
		},
		{
			name:                "opt in returns current folder after selection error",
			selectionErr:        selectionErr,
			returnCurrentFolder: true,
			currentFolderPath:   `C:\Users\Example`,
			wantPath:            `C:\Users\Example`,
			wantCurrentFolder:   true,
		},
		{
			name:                "opt in returns current folder after empty selection",
			returnCurrentFolder: true,
			currentFolderPath:   `C:\Users\Example`,
			wantPath:            `C:\Users\Example`,
			wantCurrentFolder:   true,
		},
		{
			name:                "empty current folder is rejected",
			returnCurrentFolder: true,
			wantErrText:         "native file dialog succeeded without a selected path",
			wantCurrentFolder:   true,
		},
		{
			name:                "current folder error preserves selection error",
			selectionErr:        selectionErr,
			returnCurrentFolder: true,
			currentFolderErr:    currentFolderErr,
			wantErr:             currentFolderErr,
			wantSelectionErr:    selectionErr,
			wantCurrentFolder:   true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			currentFolderCalled := false
			gotPath, gotErr := folderSelectionFallback(test.selectionErr, test.returnCurrentFolder, func() (string, error) {
				currentFolderCalled = true
				return test.currentFolderPath, test.currentFolderErr
			})
			if gotPath != test.wantPath {
				t.Fatalf("folderSelectionFallback() path = %q, want %q", gotPath, test.wantPath)
			}
			if test.wantErr != nil && !errors.Is(gotErr, test.wantErr) {
				t.Fatalf("folderSelectionFallback() error = %v, want %v", gotErr, test.wantErr)
			}
			if test.wantSelectionErr != nil && !errors.Is(gotErr, test.wantSelectionErr) {
				t.Fatalf("folderSelectionFallback() error = %v, want selection error %v", gotErr, test.wantSelectionErr)
			}
			if test.wantErrText != "" && (gotErr == nil || gotErr.Error() != test.wantErrText) {
				t.Fatalf("folderSelectionFallback() error = %v, want %q", gotErr, test.wantErrText)
			}
			if test.wantErr == nil && test.wantSelectionErr == nil && test.wantErrText == "" && gotErr != nil {
				t.Fatalf("folderSelectionFallback() error = %v, want nil", gotErr)
			}
			if currentFolderCalled != test.wantCurrentFolder {
				t.Fatalf("current-folder lookup called = %t, want %t", currentFolderCalled, test.wantCurrentFolder)
			}
		})
	}
}
