//===- IRBindings.h - Additional bindings for IR ----------------*- C++ -*-===//
//
// Part of the LLVM Project, under the Apache License v2.0 with LLVM Exceptions.
// See https://llvm.org/LICENSE.txt for license information.
// SPDX-License-Identifier: Apache-2.0 WITH LLVM-exception
//
//===----------------------------------------------------------------------===//
//
// This file defines additional C bindings for the IR component.
//
//===----------------------------------------------------------------------===//

#ifndef LLVM_BINDINGS_GO_LLVM_IRBINDINGS_H
#define LLVM_BINDINGS_GO_LLVM_IRBINDINGS_H

#include "llvm-c/Core.h"
#include "llvm-c/DebugInfo.h"
#ifdef __cplusplus
#include "llvm/IR/Metadata.h"
#include "llvm/Support/CBindingWrapping.h"
#endif

#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

struct LLVMDebugLocMetadata{
    unsigned Line;
    unsigned Col;
    LLVMMetadataRef Scope;
    LLVMMetadataRef InlinedAt;
};

LLVMMetadataRef LLVMConstantAsMetadata(LLVMValueRef Val);

LLVMMetadataRef LLVMMDString2(LLVMContextRef C, const char *Str, unsigned SLen);
LLVMMetadataRef LLVMMDNode2(LLVMContextRef C, LLVMMetadataRef *MDs,
                            unsigned Count);

void LLVMAddNamedMetadataOperand2(LLVMModuleRef M, const char *name,
                                  LLVMMetadataRef Val);
void LLVMSetMetadata2(LLVMValueRef Inst, unsigned KindID, LLVMMetadataRef MD);

void LLVMGoSetCurrentDebugLocation(LLVMBuilderRef Bref, unsigned Line,
                                  unsigned Col, LLVMMetadataRef Scope,
                                  LLVMMetadataRef InlinedAt);

struct LLVMDebugLocMetadata LLVMGoGetCurrentDebugLocation(LLVMBuilderRef Bref);

// LLVMGoBasicBlockInCycle returns whether the block can be reached from itself
// through at least one CFG edge, so it may run more than once per call.
LLVMBool LLVMGoBasicBlockInCycle(LLVMBasicBlockRef BB);

// LLVMGoGetUnderlyingObject wraps llvm::getUnderlyingObject without a limit on
// the lookup depth.
LLVMValueRef LLVMGoGetUnderlyingObject(LLVMValueRef V);

// LLVMGoCountInstructions returns the number of instructions in a function.
unsigned LLVMGoCountInstructions(LLVMValueRef Fn);

// LLVMGoGetRawDataValues wraps ConstantDataSequential::getRawDataValues. The
// bytes are in host byte order.
const char *LLVMGoGetRawDataValues(LLVMValueRef C, size_t *SizeInBytes);

// LLVMGoConstDataArray wraps ConstantDataArray::getRaw. The bytes are in host
// byte order.
LLVMValueRef LLVMGoConstDataArray(LLVMTypeRef ElementTy, const char *Data,
                                  size_t SizeInBytes);

// LLVMGoDISubprogramGetName returns the name of a DISubprogram.
const char *LLVMGoDISubprogramGetName(LLVMMetadataRef Subprogram, unsigned *Len);

// LLVMGoDISubprogramGetLinkageName returns the linkage name of a DISubprogram.
const char *LLVMGoDISubprogramGetLinkageName(LLVMMetadataRef Subprogram,
                                             unsigned *Len);

// LLVMGoAppendToUsed adds the global values to llvm.used.
void LLVMGoAppendToUsed(LLVMModuleRef M, LLVMValueRef *Values, unsigned Count);

// LLVMGoAppendToCompilerUsed adds the global values to llvm.compiler.used.
void LLVMGoAppendToCompilerUsed(LLVMModuleRef M, LLVMValueRef *Values,
                                unsigned Count);

LLVMValueRef LLVMGoGetInlineAsm(LLVMTypeRef Ty, char *AsmString,
                                size_t AsmStringSize, char *Constraints,
                                size_t ConstraintsSize, LLVMBool HasSideEffects,
                                LLVMBool IsAlignStack,
                                LLVMInlineAsmDialect Dialect, LLVMBool CanThrow);

#ifdef __cplusplus
}
#endif

#endif
