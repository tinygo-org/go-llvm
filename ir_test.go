//===- ir_test.go - Tests for ir ------------------------------------------===//
//
// Part of the LLVM Project, under the Apache License v2.0 with LLVM Exceptions.
// See https://llvm.org/LICENSE.txt for license information.
// SPDX-License-Identifier: Apache-2.0 WITH LLVM-exception
//
//===----------------------------------------------------------------------===//
//
// This file tests bindings for the ir component.
//
//===----------------------------------------------------------------------===//

package llvm

import (
	"encoding/binary"
	"strings"
	"testing"
)

func testAttribute(t *testing.T, name string) {
	ctx := NewContext()
	mod := ctx.NewModule("")
	defer mod.Dispose()

	ftyp := FunctionType(ctx.VoidType(), nil, false)
	fn := AddFunction(mod, "foo", ftyp)

	kind := AttributeKindID(name)
	attr := mod.Context().CreateEnumAttribute(kind, 0)

	fn.AddFunctionAttr(attr)
	newattr := fn.GetEnumFunctionAttribute(kind)
	if attr != newattr {
		t.Errorf("got attribute %p, want %p", newattr.C, attr.C)
	}

	text := mod.String()
	if !strings.Contains(text, " "+name+" ") {
		t.Errorf("expected attribute '%s', got:\n%s", name, text)
	}

	fn.RemoveEnumFunctionAttribute(kind)
	newattr = fn.GetEnumFunctionAttribute(kind)
	if !newattr.IsNil() {
		t.Errorf("got attribute %p, want 0", newattr.C)
	}
}

func TestAttributes(t *testing.T) {
	// Tests that our attribute constants haven't drifted from LLVM's.
	attrTests := []string{
		"sanitize_address",
		"alwaysinline",
		"builtin",
		"convergent",
		"inlinehint",
		"inreg",
		"jumptable",
		"minsize",
		"naked",
		"nest",
		"noalias",
		"nobuiltin",
		"noduplicate",
		"noimplicitfloat",
		"noinline",
		"nonlazybind",
		"nonnull",
		"noredzone",
		"noreturn",
		"nounwind",
		"optnone",
		"optsize",
		"readnone",
		"readonly",
		"returned",
		"returns_twice",
		"signext",
		"safestack",
		"ssp",
		"sspreq",
		"sspstrong",
		"sanitize_thread",
		"sanitize_memory",
		"uwtable",
		"zeroext",
		"cold",
		"nocf_check",
	}

	for _, name := range attrTests {
		if VersionMajor >= 15 && name == "uwtable" {
			// This changed from an EnumAttr to an IntAttr in LLVM 15, and testAttribute doesn't work on such attributes.
			continue
		}
		testAttribute(t, name)
	}
}

func TestDebugLoc(t *testing.T) {
	ctx := NewContext()
	mod := ctx.NewModule("")
	defer mod.Dispose()

	b := mod.NewBuilder()
	defer b.Dispose()

	d := NewDIBuilder(mod)
	defer func() {
		d.Destroy()
	}()
	file := d.CreateFile("dummy_file", "dummy_dir")
	voidInfo := d.CreateBasicType(DIBasicType{Name: "void"})
	typeInfo := d.CreateSubroutineType(DISubroutineType{
		File:       file,
		Parameters: []Metadata{voidInfo},
		Flags:      0,
	})
	scope := d.CreateFunction(file, DIFunction{
		Name:         "foo",
		LinkageName:  "foo_linkage",
		Line:         10,
		ScopeLine:    10,
		Type:         typeInfo,
		File:         file,
		IsDefinition: true,
	})

	b.SetCurrentDebugLocation(10, 20, scope, Metadata{})
	loc := b.GetCurrentDebugLocation()
	if loc.Line != 10 {
		t.Errorf("Got line %d, though wanted 10", loc.Line)
	}
	if loc.Col != 20 {
		t.Errorf("Got column %d, though wanted 20", loc.Col)
	}
	if loc.Scope.C != scope.C {
		t.Errorf("Got metadata %v as scope, though wanted %v", loc.Scope.C, scope.C)
	}
	if name := scope.SubprogramName(); name != "foo" {
		t.Errorf("Got subprogram name %q, though wanted \"foo\"", name)
	}
	if name := scope.SubprogramLinkageName(); name != "foo_linkage" {
		t.Errorf("Got subprogram linkage name %q, though wanted \"foo_linkage\"", name)
	}
}

func TestSubtypes(t *testing.T) {
	cont := NewContext()
	defer cont.Dispose()

	st_pointer := cont.StructType([]Type{cont.Int32Type(), cont.Int8Type()}, false)
	st_inner := st_pointer.Subtypes()
	if len(st_inner) != 2 {
		t.Errorf("Got size %d, though wanted 2", len(st_inner))
	}
	if st_inner[0] != cont.Int32Type() {
		t.Errorf("Expected first struct field to be int32")
	}
	if st_inner[1] != cont.Int8Type() {
		t.Errorf("Expected second struct field to be int8")
	}
}

func TestAtomicRMWBinOp(t *testing.T) {
	ctx := NewContext()
	defer ctx.Dispose()
	mod := ctx.NewModule("")
	defer mod.Dispose()
	b := ctx.NewBuilder()
	defer b.Dispose()

	fn := AddFunction(mod, "foo", FunctionType(ctx.VoidType(), nil, false))
	b.SetInsertPointAtEnd(ctx.AddBasicBlock(fn, "entry"))
	ptr := b.CreateAlloca(ctx.Int32Type(), "ptr")
	val := ConstInt(ctx.Int32Type(), 1, false)

	tests := []struct {
		name string
		op   AtomicRMWBinOp
	}{
		{"xchg", AtomicRMWBinOpXchg},
		{"add", AtomicRMWBinOpAdd},
		{"sub", AtomicRMWBinOpSub},
		{"and", AtomicRMWBinOpAnd},
		{"nand", AtomicRMWBinOpNand},
		{"or", AtomicRMWBinOpOr},
		{"xor", AtomicRMWBinOpXor},
		{"max", AtomicRMWBinOpMax},
		{"min", AtomicRMWBinOpMin},
		{"umax", AtomicRMWBinOpUMax},
		{"umin", AtomicRMWBinOpUMin},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inst := b.CreateAtomicRMW(tt.op, ptr, val, AtomicOrderingSequentiallyConsistent, false)
			if got := inst.InstructionOpcode(); got != AtomicRMW {
				t.Fatalf("got opcode %d, want %d", got, AtomicRMW)
			}
			if got := inst.AtomicRMWBinOp(); got != tt.op {
				t.Errorf("got operation %d, want %d", got, tt.op)
			}
		})
	}
	b.CreateRetVoid()
	if err := VerifyModule(mod, ReturnStatusAction); err != nil {
		t.Fatal(err)
	}
}

func TestAtomicCmpXchgOpcode(t *testing.T) {
	ctx := NewContext()
	defer ctx.Dispose()
	mod := ctx.NewModule("")
	defer mod.Dispose()
	b := ctx.NewBuilder()
	defer b.Dispose()

	fn := AddFunction(mod, "foo", FunctionType(ctx.VoidType(), nil, false))
	b.SetInsertPointAtEnd(ctx.AddBasicBlock(fn, "entry"))
	ptr := b.CreateAlloca(ctx.Int32Type(), "ptr")
	cmp := ConstInt(ctx.Int32Type(), 0, false)
	val := ConstInt(ctx.Int32Type(), 1, false)
	inst := b.CreateAtomicCmpXchg(ptr, cmp, val, AtomicOrderingSequentiallyConsistent, AtomicOrderingSequentiallyConsistent, false)
	if got := inst.InstructionOpcode(); got != AtomicCmpXchg {
		t.Errorf("got opcode %d, want %d", got, AtomicCmpXchg)
	}
	b.CreateRetVoid()
	if err := VerifyModule(mod, ReturnStatusAction); err != nil {
		t.Fatal(err)
	}
}

func TestStructTypeAtIndex(t *testing.T) {
	cont := NewContext()
	defer cont.Dispose()

	st := cont.StructType([]Type{cont.Int32Type(), cont.Int8Type(), cont.Int64Type()}, false)
	for i, want := range st.StructElementTypes() {
		if got := st.StructTypeAtIndex(i); got != want {
			t.Errorf("StructTypeAtIndex(%d) = %v, want %v", i, got, want)
		}
	}
}

func testBasicBlockContexts(t *testing.T, test func(*testing.T, Context, Value)) {
	t.Helper()
	custom := NewContext()
	defer custom.Dispose()
	for _, tc := range []struct {
		name string
		ctx  Context
	}{
		{"global", GlobalContext()},
		{"custom", custom},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := tc.ctx
			mod := ctx.NewModule("bb_context")
			defer mod.Dispose()

			fn := AddFunction(mod, "f", FunctionType(ctx.VoidType(), nil, false))
			test(t, ctx, fn)
		})
	}
}

func checkBasicBlock(t *testing.T, name string, bb BasicBlock, ctx Context, fn Value) {
	t.Helper()
	if got := bb.AsValue().Type().Context(); got.C != ctx.C {
		t.Errorf("%s: block is in context %p, want %p", name, got.C, ctx.C)
	}
	if got := bb.Parent(); got != fn {
		t.Errorf("%s: parent is %v, want %v", name, got, fn)
	}
}

// Dedicated tests keep go fix from inlining the deprecated functions.
func TestAddBasicBlock(t *testing.T) {
	testBasicBlockContexts(t, func(t *testing.T, ctx Context, fn Value) {
		receiverEntry := fn.AddBasicBlock("receiver")
		entry := AddBasicBlock(fn, "entry")
		checkBasicBlock(t, "Value.AddBasicBlock", receiverEntry, ctx, fn)
		checkBasicBlock(t, "AddBasicBlock", entry, ctx, fn)
		if got := NextBasicBlock(receiverEntry); got != entry {
			t.Errorf("AddBasicBlock: next block is %v, want %v", got, entry)
		}
	})
}

func TestInsertBasicBlock(t *testing.T) {
	testBasicBlockContexts(t, func(t *testing.T, ctx Context, fn Value) {
		entry := fn.AddBasicBlock("entry")
		receiverBefore := entry.InsertBasicBlock("receiver_before")
		before := InsertBasicBlock(entry, "before")
		checkBasicBlock(t, "BasicBlock.InsertBasicBlock", receiverBefore, ctx, fn)
		checkBasicBlock(t, "InsertBasicBlock", before, ctx, fn)
		if got := NextBasicBlock(receiverBefore); got != before {
			t.Errorf("BasicBlock.InsertBasicBlock: next block is %v, want %v", got, before)
		}
		if got := NextBasicBlock(before); got != entry {
			t.Errorf("InsertBasicBlock: next block is %v, want %v", got, entry)
		}
	})
}

func TestAggregateElement(t *testing.T) {
	ctx := NewContext()
	defer ctx.Dispose()
	i32 := ctx.Int32Type()
	one := ConstInt(i32, 1, false)
	str := ctx.ConstString("ab", false)
	structType := ctx.StructType([]Type{i32, str.Type()}, false)

	for _, test := range []struct {
		name string
		agg  Value
		idx  int
		want Value
	}{
		{"struct", ctx.ConstStruct([]Value{one, str}, false), 1, str},
		{"data array", str, 1, ConstInt(ctx.Int8Type(), 'b', false)},
		{"zeroinitializer", ConstNull(structType), 0, ConstNull(i32)},
		{"undef", Undef(structType), 1, Undef(str.Type())},
		{"out of range", str, 2, Value{}},
	} {
		if got := test.agg.AggregateElement(test.idx); got != test.want {
			t.Errorf("%s: AggregateElement(%d) = %v, want %v", test.name, test.idx, got, test.want)
		}
	}
}

func TestConstDataArray(t *testing.T) {
	ctx := NewContext()
	defer ctx.Dispose()
	i32 := ctx.Int32Type()

	data := binary.NativeEndian.AppendUint32(nil, 1)
	data = binary.NativeEndian.AppendUint32(data, 2)
	data = binary.NativeEndian.AppendUint32(data, 3)
	array := ConstDataArray(i32, data)
	want := ConstArray(i32, []Value{
		ConstInt(i32, 1, false),
		ConstInt(i32, 2, false),
		ConstInt(i32, 3, false),
	})
	if array != want {
		t.Errorf("ConstDataArray = %s, want %s", array.String(), want.String())
	}
	if !array.IsAConstantDataSequential() {
		t.Fatal("expected a ConstantDataSequential")
	}
	if got := array.RawDataValues(); string(got) != string(data) {
		t.Errorf("RawDataValues = %v, want %v", got, data)
	}

	zero := ConstDataArray(ctx.Int8Type(), make([]byte, 4))
	if !zero.IsNull() || zero.IsAConstantDataSequential() {
		t.Errorf("all zero data: got %s, want zeroinitializer", zero.String())
	}
}

func TestAppendToUsed(t *testing.T) {
	ctx := NewContext()
	defer ctx.Dispose()
	mod := ctx.NewModule("")
	defer mod.Dispose()

	ftyp := FunctionType(ctx.VoidType(), nil, false)
	a := AddFunction(mod, "a", ftyp)
	b := AddFunction(mod, "b", ftyp)
	g := AddGlobal(mod, ctx.Int32Type(), "g")

	mod.AppendToUsed(a, g)
	mod.AppendToUsed(a, b)
	mod.AppendToCompilerUsed(b)

	for _, tc := range []struct {
		name string
		want []Value
	}{
		{"llvm.used", []Value{a, g, b}},
		{"llvm.compiler.used", []Value{b}},
	} {
		used := mod.NamedGlobal(tc.name)
		if used.IsNil() {
			t.Fatalf("%s is missing", tc.name)
		}
		if section := used.Section(); section != "llvm.metadata" {
			t.Errorf("%s: got section %q, want \"llvm.metadata\"", tc.name, section)
		}
		init := used.Initializer()
		if n := init.OperandsCount(); n != len(tc.want) {
			t.Fatalf("%s: got %d values, want %d", tc.name, n, len(tc.want))
		}
		for i, want := range tc.want {
			if got := init.Operand(i); got.C != want.C {
				t.Errorf("%s: value %d is %s, want %s", tc.name, i, got.Name(), want.Name())
			}
		}
	}
}

func TestValueKind(t *testing.T) {
	ctx := NewContext()
	defer ctx.Dispose()
	mod := ctx.NewModule("")
	defer mod.Dispose()
	i32 := ctx.Int32Type()
	ptr := PointerType(i32, 0)
	global := AddGlobal(mod, i32, "global")
	fn := AddFunction(mod, "fn", FunctionType(i32, []Type{i32}, false))
	entry := ctx.AddBasicBlock(fn, "entry")
	builder := ctx.NewBuilder()
	defer builder.Dispose()
	builder.SetInsertPointAtEnd(entry)
	add := builder.CreateAdd(fn.Param(0), ConstInt(i32, 1, false), "")
	ret := builder.CreateRet(add)

	for _, tc := range []struct {
		name  string
		value Value
		want  ValueKind
	}{
		{"argument", fn.Param(0), ArgumentValueKind},
		{"basic block", entry.AsValue(), BasicBlockValueKind},
		{"function", fn, FunctionValueKind},
		{"global", global, GlobalVariableValueKind},
		{"constant expression", ConstPtrToInt(global, i32), ConstantExprValueKind},
		{"int", ConstInt(i32, 0, false), ConstantIntValueKind},
		{"float", ConstFloat(ctx.DoubleType(), 1), ConstantFPValueKind},
		{"null pointer", ConstPointerNull(ptr), ConstantPointerNullValueKind},
		{"zero array", ConstNull(ArrayType(i32, 2)), ConstantAggregateZeroValueKind},
		{"undef", Undef(i32), UndefValueValueKind},
		{"add", add, InstructionValueKind},
		{"ret", ret, InstructionValueKind},
	} {
		if got := tc.value.ValueKind(); got != tc.want {
			t.Errorf("%s: got kind %d, want %d", tc.name, got, tc.want)
		}
	}
}
