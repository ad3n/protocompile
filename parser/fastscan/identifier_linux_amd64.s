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

#include "textflag.h"

// Each 16-byte slot holds one constant used by the byte comparisons below.
DATA identifierMasks<>+0(SB)/8, $0x2020202020202020
DATA identifierMasks<>+8(SB)/8, $0x2020202020202020
DATA identifierMasks<>+16(SB)/8, $0x1f1f1f1f1f1f1f1f
DATA identifierMasks<>+24(SB)/8, $0x1f1f1f1f1f1f1f1f
DATA identifierMasks<>+32(SB)/8, $0x9a9a9a9a9a9a9a9a
DATA identifierMasks<>+40(SB)/8, $0x9a9a9a9a9a9a9a9a
DATA identifierMasks<>+48(SB)/8, $0x5050505050505050
DATA identifierMasks<>+56(SB)/8, $0x5050505050505050
DATA identifierMasks<>+64(SB)/8, $0x8a8a8a8a8a8a8a8a
DATA identifierMasks<>+72(SB)/8, $0x8a8a8a8a8a8a8a8a
DATA identifierMasks<>+80(SB)/8, $0x5f5f5f5f5f5f5f5f
DATA identifierMasks<>+88(SB)/8, $0x5f5f5f5f5f5f5f5f
GLOBL identifierMasks<>(SB), RODATA|NOPTR, $96

// Return the first invalid byte, or the end of the last complete 16-byte block.
TEXT ·identifierPrefixSSE2(SB), NOSPLIT, $0-32
	MOVQ input_base+0(FP), SI
	MOVQ input_len+8(FP), CX
	XORQ AX, AX
	ANDQ $-16, CX
	JZ done

	MOVOU identifierMasks<>+0(SB), X4
	MOVOU identifierMasks<>+16(SB), X5
	MOVOU identifierMasks<>+32(SB), X6
	MOVOU identifierMasks<>+48(SB), X7
	MOVOU identifierMasks<>+64(SB), X8
	MOVOU identifierMasks<>+80(SB), X9

block:
	MOVOU (SI)(AX*1), X0

	// Adding 0x1f maps lowercase a..z to signed bytes -128..-103.
	MOVO X0, X1
	POR X4, X1
	PADDB X5, X1
	MOVO X6, X2
	PCMPGTB X1, X2

	// Adding 0x50 maps 0..9 to signed bytes -128..-119.
	MOVO X0, X1
	PADDB X7, X1
	MOVO X8, X3
	PCMPGTB X1, X3

	PCMPEQB X9, X0
	POR X2, X0
	POR X3, X0
	PMOVMSKB X0, DX
	XORL $0xffff, DX
	JNZ invalid

	ADDQ $16, AX
	CMPQ AX, CX
	JB block

done:
	MOVQ AX, ret+24(FP)
	RET

invalid:
	BSFL DX, DX
	ADDQ DX, AX
	JMP done
