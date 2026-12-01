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

package fastscan

import (
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestIdentifierPrefix(t *testing.T) {
	t.Parallel()
	const allowed = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"
	var storage [16 + 81]byte
	for i := range storage {
		storage[i] = allowed[i%len(allowed)]
	}

	for offset := range 16 {
		input := storage[offset : offset+81]
		for length := range len(input) + 1 {
			if got := identifierPrefix(input[:length]); got != length {
				t.Fatalf("offset %d: valid prefix = %d, want %d", offset, got, length)
			}
		}

		for pos, original := range input {
			for value := range 256 {
				input[pos] = byte(value)
				want := pos
				if strings.IndexByte(allowed, byte(value)) >= 0 {
					want = len(input)
				}

				if got := identifierPrefix(input); got != want {
					t.Fatalf("offset %d, position %d, byte %#02x: got %d, want %d", offset, pos, value, got, want)
				}
			}

			input[pos] = original
		}
	}
}

func TestLongIdentifierAcrossBuffers(t *testing.T) {
	t.Parallel()
	const next = "next"
	for _, size := range []int{15, 16, 17, 31, 32, 33, 63, 64, 65, 4095, 4096, 4097} {
		name := "Test_" + strings.Repeat("z", size-6) + "9"
		input := "\t" + name + "." + next
		for _, r := range []io.Reader{
			strings.NewReader(input),
			iotest.OneByteReader(strings.NewReader(input)),
			iotest.DataErrReader(strings.NewReader(input)),
		} {
			lexer := newLexer(r)
			token, text, err := lexer.Lex()
			if err != nil || token != identifierToken || text != name || lexer.prevTokenCol != 8 || lexer.curCol != 8+size {
				t.Fatalf("size %d: first token %v length %d at %d..%d, err %v", size, token, len(text), lexer.prevTokenCol, lexer.curCol, err)
			}

			token, _, err = lexer.Lex()
			if err != nil || token != periodToken || lexer.prevTokenCol != 8+size {
				t.Fatalf("size %d: period token %v at %d, err %v", size, token, lexer.prevTokenCol, err)
			}

			token, text, err = lexer.Lex()
			if err != nil || token != identifierToken || text != next || lexer.prevTokenCol != 9+size {
				t.Fatalf("size %d: next token %v %q at %d, err %v", size, token, text, lexer.prevTokenCol, err)
			}
		}
	}
}
