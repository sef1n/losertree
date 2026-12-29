// Package GPACKAGE holds the genny templates used to generate concrete
// losertree variants. GTYPE is replaced with the key type by the directives
// below; edit the .tmpl files and run `go generate ./genericTemplate`.
//
// A new key type needs a type-specific template for deadValGTYPE (see
// generic_distinct_int.tmpl and generic_distinct_float64.tmpl). The remaining
// templates are shared by every key type and build variant.
package GPACKAGE

//go:generate genny -in=generic_distinct_int.tmpl -pkg=losertree -out=../g_distinct_int.go gen "GTYPE=int GPACKAGE=losertree"
//go:generate genny -in=generic_common.tmpl -pkg=losertree -out=../g_common_int.go gen "GTYPE=int GPACKAGE=losertree"

//go:generate genny -in=generic_core.tmpl -pkg=losertree -out=../g_unsafe_int_core_std.go gen "GTYPE=int GMVTYPE=Int GPACKAGE=losertree GCONSTRAINT=!safe GLEAVES_CONTAINER=leavesPtr GNODES_CONTAINER=nodesPtr GDEAD_VAL=deadValInt()"
//go:generate genny -in=generic_core.tmpl -pkg=losertree -out=../g_unsafe_int_core_mv.go gen "GTYPE=int GMVTYPE=MaxValInt GPACKAGE=losertree GCONSTRAINT=!safe GLEAVES_CONTAINER=leavesPtr GNODES_CONTAINER=nodesPtr GDEAD_VAL=t.dead"
//go:generate genny -in=generic_standart.tmpl -pkg=losertree -out=../g_unsafe_int_standart.go gen "GTYPE=int GPACKAGE=losertree GCONSTRAINT=!safe GLEAVES_CONTAINER=leavesPtr GNODES_CONTAINER=nodesPtr"
//go:generate genny -in=generic_maxVal.tmpl -pkg=losertree -out=../g_unsafe_int_maxVal.go gen "GTYPE=int GPACKAGE=losertree GCONSTRAINT=!safe GLEAVES_CONTAINER=leavesPtr GNODES_CONTAINER=nodesPtr"
//go:generate genny -in=generic_unsafe_adapters.tmpl -pkg=losertree -out=../g_unsafe_int_adapters.go gen "GTYPE=int GPACKAGE=losertree"

//go:generate genny -in=generic_core.tmpl -pkg=losertree -out=../g_safe_int_core_std.go gen "GTYPE=int GMVTYPE=Int GPACKAGE=losertree GCONSTRAINT=safe GLEAVES_CONTAINER=leavesSlice GNODES_CONTAINER=nodesSlice GDEAD_VAL=deadValInt()"
//go:generate genny -in=generic_core.tmpl -pkg=losertree -out=../g_safe_int_core_mv.go gen "GTYPE=int GMVTYPE=MaxValInt GPACKAGE=losertree GCONSTRAINT=safe GLEAVES_CONTAINER=leavesSlice GNODES_CONTAINER=nodesSlice GDEAD_VAL=t.dead"
//go:generate genny -in=generic_standart.tmpl -pkg=losertree -out=../g_safe_int_standart.go gen "GTYPE=int GPACKAGE=losertree GCONSTRAINT=safe GLEAVES_CONTAINER=leavesSlice GNODES_CONTAINER=nodesSlice"
//go:generate genny -in=generic_maxVal.tmpl -pkg=losertree -out=../g_safe_int_maxVal.go gen "GTYPE=int GPACKAGE=losertree GCONSTRAINT=safe GLEAVES_CONTAINER=leavesPtr GNODES_CONTAINER=nodesPtr"
//go:generate genny -in=generic_safe_adapters.tmpl -pkg=losertree -out=../g_safe_int_adapters.go gen "GTYPE=int GPACKAGE=losertree"

//go:generate genny -in=generic_distinct_float64.tmpl -pkg=losertree -out=../g_distinct_float64.go gen "GTYPE=float64 GPACKAGE=losertree"
//go:generate genny -in=generic_common.tmpl -pkg=losertree -out=../g_common_float64.go gen "GTYPE=float64 GPACKAGE=losertree"

//go:generate genny -in=generic_core.tmpl -pkg=losertree -out=../g_unsafe_float64_core_std.go gen "GTYPE=float64 GMVTYPE=Float64 GPACKAGE=losertree GCONSTRAINT=!safe GLEAVES_CONTAINER=leavesPtr GNODES_CONTAINER=nodesPtr GDEAD_VAL=deadValFloat64()"
//go:generate genny -in=generic_core.tmpl -pkg=losertree -out=../g_unsafe_float64_core_mv.go gen "GTYPE=float64 GMVTYPE=MaxValFloat64 GPACKAGE=losertree GCONSTRAINT=!safe GLEAVES_CONTAINER=leavesPtr GNODES_CONTAINER=nodesPtr GDEAD_VAL=t.dead"
//go:generate genny -in=generic_standart.tmpl -pkg=losertree -out=../g_unsafe_float64_standart.go gen "GTYPE=float64 GPACKAGE=losertree GCONSTRAINT=!safe GLEAVES_CONTAINER=leavesPtr GNODES_CONTAINER=nodesPtr"
//go:generate genny -in=generic_maxVal.tmpl -pkg=losertree -out=../g_unsafe_float64.go gen "GTYPE=float64 GPACKAGE=losertree GCONSTRAINT=!safe GLEAVES_CONTAINER=leavesPtr GNODES_CONTAINER=nodesPtr"
//go:generate genny -in=generic_unsafe_adapters.tmpl -pkg=losertree -out=../g_unsafe_float64_adapters.go gen "GTYPE=float64 GPACKAGE=losertree"

//go:generate genny -in=generic_core.tmpl -pkg=losertree -out=../g_safe_float64_core_std.go gen "GTYPE=float64 GMVTYPE=Float64 GPACKAGE=losertree GCONSTRAINT=safe GLEAVES_CONTAINER=leavesSlice GNODES_CONTAINER=nodesSlice GDEAD_VAL=deadValFloat64()"
//go:generate genny -in=generic_core.tmpl -pkg=losertree -out=../g_safe_float64_core_mv.go gen "GTYPE=float64 GMVTYPE=MaxValFloat64 GPACKAGE=losertree GCONSTRAINT=safe GLEAVES_CONTAINER=leavesSlice GNODES_CONTAINER=nodesSlice GDEAD_VAL=t.dead"
//go:generate genny -in=generic_standart.tmpl -pkg=losertree -out=../g_safe_float64_standart.go gen "GTYPE=float64 GPACKAGE=losertree GCONSTRAINT=safe GLEAVES_CONTAINER=leavesSlice GNODES_CONTAINER=nodesSlice"
//go:generate genny -in=generic_maxVal.tmpl -pkg=losertree -out=../g_safe_float64.go gen "GTYPE=float64 GPACKAGE=losertree GCONSTRAINT=safe GLEAVES_CONTAINER=leavesPtr GNODES_CONTAINER=nodesPtr"
//go:generate genny -in=generic_safe_adapters.tmpl -pkg=losertree -out=../g_safe_float64_adapters.go gen "GTYPE=float64 GPACKAGE=losertree"
