// Package GPACKAGE holds the genny templates used to generate concrete
// losertree variants. GTYPE is replaced with the key type by the directives
// below; edit the .tmpl files and run `go generate ./genericTemplate`.
//
// A new key type needs a type-specific template for deadValGTYPE and the
// battle functions (see generic_int.tmpl and generic_float64.tmpl); the
// remaining templates are shared by every variant.
package GPACKAGE

// GTYPE is a stand-in for the key type while editing templates in the IDE.
// genny replaces GTYPE with the concrete type during generation, so this
// alias is only for editor tooling and is not part of the generated code.
type GTYPE = int

//go:generate genny -in=generic_core.tmpl -pkg=losertree -out=../generic_core_int.go gen "GTYPE=int GPACKAGE=losertree"
//go:generate genny -in=generic_distinct_int.tmpl -pkg=losertree -out=../generic_distinct_int.go gen "GTYPE=int GPACKAGE=losertree"

//go:generate genny -in=generic_build_dependend_sort_api.tmpl -pkg=losertree -out=../generic_unsafe_int_sort_api.go gen "GTYPE=int GPACKAGE=losertree GCONSTRAINT=!safe GLEAVES_CONTAINER=leavesPtr GNODES_CONTAINER=nodesPtr"
//go:generate genny -in=generic_unsafe_structs.tmpl -pkg=losertree -out=../generic_unsafe_int_structs.go gen "GTYPE=int GPACKAGE=losertree"
//go:generate genny -in=generic_unsafe_adapters.tmpl -pkg=losertree -out=../generic_unsafe_int_adapters.go gen "GTYPE=int GPACKAGE=losertree"

//go:generate genny -in=generic_build_dependend_sort_api.tmpl -pkg=losertree -out=../generic_safe_int_sort_api.go gen "GTYPE=int GPACKAGE=losertree GCONSTRAINT=safe GLEAVES_CONTAINER=leavesSlice GNODES_CONTAINER=nodesSlice"
//go:generate genny -in=generic_safe_structs.tmpl -pkg=losertree -out=../generic_safe_int_structs.go gen "GTYPE=int GPACKAGE=losertree"
//go:generate genny -in=generic_safe_adapters.tmpl -pkg=losertree -out=../generic_safe_int_adapters.go gen "GTYPE=int GPACKAGE=losertree"

//go:generate genny -in=generic_core.tmpl -pkg=losertree -out=../generic_core_float64.go gen "GTYPE=float64 GPACKAGE=losertree"
//go:generate genny -in=generic_distinct_float64.tmpl -pkg=losertree -out=../generic_distinct_float64.go gen "GTYPE=float64 GPACKAGE=losertree"

//go:generate genny -in=generic_build_dependend_sort_api.tmpl -pkg=losertree -out=../generic_unsafe_float64_sort_api.go gen "GTYPE=float64 GPACKAGE=losertree GCONSTRAINT=!safe GLEAVES_CONTAINER=leavesPtr GNODES_CONTAINER=nodesPtr"
//go:generate genny -in=generic_unsafe_structs.tmpl -pkg=losertree -out=../generic_unsafe_float64_structs.go gen "GTYPE=float64 GPACKAGE=losertree"
//go:generate genny -in=generic_unsafe_adapters.tmpl -pkg=losertree -out=../generic_unsafe_float64.go gen "GTYPE=float64 GPACKAGE=losertree"

//go:generate genny -in=generic_build_dependend_sort_api.tmpl -pkg=losertree -out=../generic_safe_float64_sort_api.go gen "GTYPE=float64 GPACKAGE=losertree GCONSTRAINT=safe GLEAVES_CONTAINER=leavesSlice GNODES_CONTAINER=nodesSlice"
//go:generate genny -in=generic_safe_structs.tmpl -pkg=losertree -out=../generic_safe_float64_structs.go gen "GTYPE=float64 GPACKAGE=losertree"
//go:generate genny -in=generic_safe_adapters.tmpl -pkg=losertree -out=../generic_safe_float64.go gen "GTYPE=float64 GPACKAGE=losertree"
