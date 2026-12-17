// Copyright (c) 2018 Palantir Technologies. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package gopath

import (
	"path/filepath"
	"strings"
)

// TrimPrefix trims everything up to the first /src/ as a heuristic for limiting the file to the go import path. This is a
// very simple heuristic that will break if the GOPATH exists in a directory with /src/ in the path
// (e.g. ~/src/go/src/github...), but is considered best-effort.
//
// If the provided path is not absolute, it is returned unmodified.
func TrimPrefix(absolutePath string) string {
	// Paths recorded in binaries built with -trimpath (or -gcflags=-trimpath) are already in import-path form, and
	// cutting at /src/ would truncate them if the module path or module contains a "src" directory.
	if !filepath.IsAbs(absolutePath) {
		return absolutePath
	}
	const srcDir = `/src/`
	if _, after, ok := strings.Cut(absolutePath, srcDir); ok {
		return after
	}
	return absolutePath
}
