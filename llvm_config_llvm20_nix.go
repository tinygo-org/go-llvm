//go:build !byollvm && nixllvm && llvm20

package llvm

// #cgo CPPFLAGS: -D__STDC_CONSTANT_MACROS -D__STDC_FORMAT_MACROS -D__STDC_LIMIT_MACROS
// #cgo CXXFLAGS: -std=c++17
// #cgo darwin LDFLAGS: -lLLVM
// #cgo linux LDFLAGS: -lLLVM-20
import "C"

type run_build_sh int
