// Copyright 2020-2026 Buf Technologies, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build !purego

package fastscan

import (
	"os"
	"syscall"
	"testing"
)

func TestIdentifierSSE2AtPageBoundary(t *testing.T) {
	t.Parallel()
	pageSize := os.Getpagesize()
	pages, err := syscall.Mmap(-1, 0, 2*pageSize, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := syscall.Munmap(pages); err != nil {
			t.Error(err)
		}
	}()

	if err := syscall.Mprotect(pages[pageSize:], syscall.PROT_NONE); err != nil {
		t.Fatal(err)
	}

	for i := range pages[:pageSize] {
		pages[i] = 'Z'
	}

	for size := range 129 {
		input := pages[pageSize-size : pageSize : pageSize]
		if got, want := identifierPrefixSSE2(input), size&^15; got != want {
			t.Fatalf("size %d: SIMD blocks end at %d, want %d", size, got, want)
		}

		if got := identifierPrefix(input); got != size {
			t.Fatalf("size %d: prefix ends at %d", size, got)
		}
	}
}
