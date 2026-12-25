package main

import (
	"strings"
	"testing"
)

// Runs on Windows or Wine: lists a folder every PC has.
func TestFolderItems(t *testing.T) {
	for _, x := range folderItems(`C:\`) {
		if strings.EqualFold(x[0], "windows") && strings.EqualFold(x[1], "windows") {
			return
		}
	}
	t.Errorf("no Windows folder in %v", folderItems(`C:\`))
}
