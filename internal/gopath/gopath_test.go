// Copyright (c) 2026 Palantir Technologies. All rights reserved.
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

//go:build !windows

package gopath_test

import (
	"testing"

	"github.com/palantir/witchcraft-go-logging/internal/gopath"
	"github.com/stretchr/testify/assert"
)

func TestTrimPrefix(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   string
		want string
	}{
		{
			name: "absolute GOPATH path is trimmed to import path",
			in:   "/home/user/go/src/github.com/org/repo/pkg/file.go",
			want: "github.com/org/repo/pkg/file.go",
		},
		{
			name: "absolute path is trimmed at first /src/",
			in:   "/home/user/go/src/github.com/org/repo/src/pkg/file.go",
			want: "github.com/org/repo/src/pkg/file.go",
		},
		{
			name: "absolute path without /src/ is returned unmodified",
			in:   "/home/user/project/pkg/file.go",
			want: "/home/user/project/pkg/file.go",
		},
		{
			name: "trimpath module path is returned unmodified",
			in:   "github.com/org/repo/pkg/file.go",
			want: "github.com/org/repo/pkg/file.go",
		},
		{
			name: "trimpath module path containing src directory is returned unmodified",
			in:   "github.com/org/repo/src/pkg/file.go",
			want: "github.com/org/repo/src/pkg/file.go",
		},
		{
			name: "trimpath module cache path is returned unmodified",
			in:   "golang.org/x/sync@v0.25.0/errgroup/errgroup.go",
			want: "golang.org/x/sync@v0.25.0/errgroup/errgroup.go",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, gopath.TrimPrefix(tc.in))
		})
	}
}
