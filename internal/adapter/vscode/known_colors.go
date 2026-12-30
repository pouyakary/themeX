package vscode

import (
	"embed"
	"encoding/json"
	"strings"
)

// The list VS Code checks its own styles against, as it is in the VS Code
// repository. It is named after the release it comes from.
// Copyright (c) Microsoft Corporation, MIT License.
//
//go:embed known_colors/*.json
var knownColorsFile embed.FS

var knownColorsVersion, knownColors = readKnownColors()

func readKnownColors() (version string, colors map[string]bool) {
	files, err := knownColorsFile.ReadDir("known_colors")
	if err != nil {
		panic(err)
	}
	file := files[0].Name()
	data, err := knownColorsFile.ReadFile("known_colors/" + file)
	if err != nil {
		panic(err)
	}
	var list struct{ Colors []string }
	if err := json.Unmarshal(data, &list); err != nil {
		panic(file + ": " + err.Error())
	}
	colors = map[string]bool{}
	for _, name := range list.Colors {
		colors[name] = true
	}
	return strings.TrimSuffix(file, ".json"), colors
}

// The list has CSS variables, such as --vscode-sideBar-background for
// sideBar.background. No key has a dash of its own.
func isKnownColor(key string) bool {
	return !strings.Contains(key, "-") && knownColors["--vscode-"+strings.ReplaceAll(key, ".", "-")]
}
