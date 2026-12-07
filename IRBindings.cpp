//===- IRBindings.cpp - Additional bindings for ir ------------------------===//
//
// Part of the LLVM Project, under the Apache License v2.0 with LLVM Exceptions.
// See https://llvm.org/LICENSE.txt for license information.
// SPDX-License-Identifier: Apache-2.0 WITH LLVM-exception
//
//===----------------------------------------------------------------------===//
//
// This file defines additional C bindings for the ir component.
//
//===----------------------------------------------------------------------===//

#include "IRBindings.h"
#include "llvm/ADT/SCCIterator.h"
#include "llvm/Analysis/ValueTracking.h"
#include "llvm/IR/Attributes.h"
#include "llvm/IR/CFG.h"
#include "llvm/IR/Constants.h"
#include "llvm/IR/DebugLoc.h"
#include "llvm/IR/DebugInfoMetadata.h"
#include "llvm/IR/Function.h"
#include "llvm/IR/IRBuilder.h"
#include "llvm/IR/LLVMContext.h"
#include "llvm/IR/Module.h"
#include "llvm/Transforms/Utils/ModuleUtils.h"

using namespace llvm;

LLVMMetadataRef LLVMConstantAsMetadata(LLVMValueRef C) {
  return wrap(ConstantAsMetadata::get(unwrap<Constant>(C)));
}

LLVMMetadataRef LLVMMDString2(LLVMContextRef C, const char *Str, unsigned SLen) {
  return wrap(MDString::get(*unwrap(C), StringRef(Str, SLen)));
}

LLVMMetadataRef LLVMMDNode2(LLVMContextRef C, LLVMMetadataRef *MDs,
                            unsigned Count) {
  return wrap(
      MDNode::get(*unwrap(C), ArrayRef<Metadata *>(unwrap(MDs), Count)));
}

void LLVMAddNamedMetadataOperand2(LLVMModuleRef M, const char *name,
                                  LLVMMetadataRef Val) {
  NamedMDNode *N = unwrap(M)->getOrInsertNamedMetadata(name);
  if (!N)
    return;
  if (!Val)
    return;
  N->addOperand(unwrap<MDNode>(Val));
}

void LLVMSetMetadata2(LLVMValueRef Inst, unsigned KindID, LLVMMetadataRef MD) {
  MDNode *N = MD ? unwrap<MDNode>(MD) : nullptr;
  unwrap<Instruction>(Inst)->setMetadata(KindID, N);
}

void LLVMGoSetCurrentDebugLocation(LLVMBuilderRef Bref, unsigned Line,
                                  unsigned Col, LLVMMetadataRef Scope,
                                  LLVMMetadataRef InlinedAt) {
  if (!Scope)
    unwrap(Bref)->SetCurrentDebugLocation(DebugLoc());
  else
    unwrap(Bref)->SetCurrentDebugLocation(DILocation::get(
        unwrap<MDNode>(Scope)->getContext(), Line, Col, unwrap<MDNode>(Scope),
        InlinedAt ? unwrap<MDNode>(InlinedAt) : nullptr));
}

LLVMDebugLocMetadata LLVMGoGetCurrentDebugLocation(LLVMBuilderRef Bref) {
  const auto& Loc = unwrap(Bref)->getCurrentDebugLocation();
  const auto* InlinedAt = Loc.getInlinedAt();
  const LLVMDebugLocMetadata md{
    Loc.getLine(),
    Loc.getCol(),
    wrap(Loc.getScope()),
    InlinedAt == nullptr ? nullptr : wrap(InlinedAt->getRawInlinedAt()),
  };
  return md;
}

LLVMValueRef LLVMGoGetInlineAsm(LLVMTypeRef Ty, char *AsmString,
                                size_t AsmStringSize, char *Constraints,
                                size_t ConstraintsSize, LLVMBool HasSideEffects,
                                LLVMBool IsAlignStack,
                                LLVMInlineAsmDialect Dialect, LLVMBool CanThrow)
{
  return LLVMGetInlineAsm(Ty, AsmString,
                          AsmStringSize, Constraints,
                          ConstraintsSize, HasSideEffects,
                          IsAlignStack,
                          Dialect, CanThrow);
}

LLVMBool LLVMGoBasicBlockInCycle(LLVMBasicBlockRef BB) {
  // The SCC that contains BB is the last one that is visited when starting at
  // BB. It has a cycle when it has more than one block or a self edge.
  bool InCycle = false;
  for (auto I = scc_begin(unwrap(BB)); !I.isAtEnd(); ++I)
    InCycle = I.hasCycle();
  return InCycle;
}

LLVMValueRef LLVMGoGetUnderlyingObject(LLVMValueRef V) {
  // A MaxLookup of 0 means no limit.
  return wrap(getUnderlyingObject(unwrap(V), 0));
}

unsigned LLVMGoCountInstructions(LLVMValueRef Fn) {
  unsigned N = 0;
  for (const BasicBlock &BB : *unwrap<Function>(Fn))
    N += BB.size();
  return N;
}

const char *LLVMGoGetRawDataValues(LLVMValueRef C, size_t *SizeInBytes) {
  StringRef Data = unwrap<ConstantDataSequential>(C)->getRawDataValues();
  *SizeInBytes = Data.size();
  return Data.data();
}

LLVMValueRef LLVMGoConstDataArray(LLVMTypeRef ElementTy, const char *Data,
                                  size_t SizeInBytes) {
  Type *Ty = unwrap(ElementTy);
  size_t Len = SizeInBytes / (Ty->getPrimitiveSizeInBits() / 8);
  return wrap(ConstantDataArray::getRaw(StringRef(Data, SizeInBytes), Len, Ty));
}

const char *LLVMGoDISubprogramGetName(LLVMMetadataRef Subprogram, unsigned *Len) {
  StringRef Name = unwrap<DISubprogram>(Subprogram)->getName();
  *Len = Name.size();
  return Name.data();
}

const char *LLVMGoDISubprogramGetLinkageName(LLVMMetadataRef Subprogram,
                                             unsigned *Len) {
  StringRef Name = unwrap<DISubprogram>(Subprogram)->getLinkageName();
  *Len = Name.size();
  return Name.data();
}

static SmallVector<GlobalValue *, 8> unwrapGlobalValues(LLVMValueRef *Values,
                                                        unsigned Count) {
  SmallVector<GlobalValue *, 8> GVs;
  for (unsigned i = 0; i < Count; i++)
    GVs.push_back(unwrap<GlobalValue>(Values[i]));
  return GVs;
}

void LLVMGoAppendToUsed(LLVMModuleRef M, LLVMValueRef *Values, unsigned Count) {
  appendToUsed(*unwrap(M), unwrapGlobalValues(Values, Count));
}

void LLVMGoAppendToCompilerUsed(LLVMModuleRef M, LLVMValueRef *Values,
                                unsigned Count) {
  appendToCompilerUsed(*unwrap(M), unwrapGlobalValues(Values, Count));
}
