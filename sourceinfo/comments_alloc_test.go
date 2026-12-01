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

package sourceinfo

import (
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/ad3n/protocompile/parser"
	"github.com/ad3n/protocompile/reporter"
)

func TestGenerateSourceInfoKeepsCommentsAcrossCalls(t *testing.T) {
	const source = `syntax = "proto3";

// message
message A {
  string
  // field name
  f = 1; // trailing
}
`
	file, err := parser.Parse("comments.proto", strings.NewReader(source), reporter.NewHandler(nil))
	if err != nil {
		t.Fatal(err)
	}

	findLocation := func(info *descriptorpb.SourceCodeInfo, path ...int32) *descriptorpb.SourceCodeInfo_Location {
		t.Helper()
		for _, location := range info.Location {
			if slices.Equal(location.Path, path) {
				return location
			}
		}

		t.Fatalf("missing source location %v", path)
		return nil
	}

	extra := GenerateSourceInfo(file, nil, WithExtraComments())
	for range 32 {
		standard := GenerateSourceInfo(file, nil)
		if got := findLocation(standard, 4, 0).GetLeadingComments(); got != " message\n" {
			t.Fatalf("wrong message comments: %q", got)
		}

		if got := findLocation(standard, 4, 0, 2, 0).GetTrailingComments(); got != " trailing\n" {
			t.Fatalf("wrong field comments: %q", got)
		}

		if got := findLocation(standard, 4, 0, 2, 0, 1).GetLeadingComments(); got != "" {
			t.Fatalf("standard source info included an extra comment: %q", got)
		}
	}

	if got := findLocation(extra, 4, 0, 2, 0, 1).GetLeadingComments(); got != " field name\n" {
		t.Fatalf("wrong field name comments in retained source info: %q", got)
	}
}

func TestLeadingCommentGroupingAllocations(t *testing.T) {
	const source = `syntax = "proto3";

// detached

// leading
message A {}
`
	file, err := parser.Parse("comments.proto", strings.NewReader(source), reporter.NewHandler(nil))
	if err != nil {
		t.Fatal(err)
	}

	sci := sourceCodeInfo{file: file}
	message := file.Decls[0]
	detached, leading := sci.getLeadingComments(message)
	if len(detached) != 1 || detached[0].Index(0).RawText() != "// detached" || leading.Index(0).RawText() != "// leading" {
		t.Fatal("incorrect comment attribution")
	}

	allocs := testing.AllocsPerRun(100, func() {
		sci.getLeadingComments(message)
	})
	if allocs != 0 {
		t.Fatalf("grouping comments allocated %v times per call, want 0", allocs)
	}
}
