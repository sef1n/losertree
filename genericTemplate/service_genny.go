// Package _G_PACKAGE_ holds the genny templates used to generate concrete
// losertree variants. _G_TYPE_ is replaced with the key type by the directives
// below; edit the .tmpl files and run `go generate ./genericTemplate`.
//
// A new key type needs a type-specific template for deadVal_G_TYPE_ (see
// generic_distinct_int.tmpl and generic_distinct_float64.tmpl). The remaining
// templates are shared by every key type and build variant.
package _G_PACKAGE_

//go:generate genny -in=generic_distinct_int.tmpl -pkg=losertree -out=../g_distinct_int.go gen "_G_TYPE_=int _G_PACKAGE_=losertree"
//go:generate genny -in=generic_common.tmpl -pkg=losertree -out=../g_common_int.go gen "_G_TYPE_=int _G_PACKAGE_=losertree"

//go:generate genny -in=generic_core.tmpl -pkg=losertree -out=../g_unsafe_int_core_std.go gen "_G_TYPE_=int _G_MV_TYPE_=Int _G_PACKAGE_=losertree _G_CONSTRAINT_=!safe _G_LEAVES_CONTAINER_=leavesPtr _G_NODES_CONTAINER_=nodesPtr _G_DEAD_VAL_=deadValInt()"
//go:generate genny -in=generic_core.tmpl -pkg=losertree -out=../g_unsafe_int_core_mv.go gen "_G_TYPE_=int _G_MV_TYPE_=MaxValInt _G_PACKAGE_=losertree _G_CONSTRAINT_=!safe _G_LEAVES_CONTAINER_=leavesPtr _G_NODES_CONTAINER_=nodesPtr _G_DEAD_VAL_=t.dead"
//go:generate genny -in=generic_standart.tmpl -pkg=losertree -out=../g_unsafe_int_standart.go gen "_G_TYPE_=int _G_PACKAGE_=losertree _G_CONSTRAINT_=!safe _G_LEAVES_CONTAINER_=leavesPtr _G_NODES_CONTAINER_=nodesPtr"
//go:generate genny -in=generic_maxVal.tmpl -pkg=losertree -out=../g_unsafe_int_maxVal.go gen "_G_TYPE_=int _G_PACKAGE_=losertree _G_CONSTRAINT_=!safe _G_LEAVES_CONTAINER_=leavesPtr _G_NODES_CONTAINER_=nodesPtr"
//go:generate genny -in=generic_unsafe_adapters.tmpl -pkg=losertree -out=../g_unsafe_int_adapters.go gen "_G_TYPE_=int _G_PACKAGE_=losertree"

//go:generate genny -in=generic_core.tmpl -pkg=losertree -out=../g_safe_int_core_std.go gen "_G_TYPE_=int _G_MV_TYPE_=Int _G_PACKAGE_=losertree _G_CONSTRAINT_=safe _G_LEAVES_CONTAINER_=leavesSlice _G_NODES_CONTAINER_=nodesSlice _G_DEAD_VAL_=deadValInt()"
//go:generate genny -in=generic_core.tmpl -pkg=losertree -out=../g_safe_int_core_mv.go gen "_G_TYPE_=int _G_MV_TYPE_=MaxValInt _G_PACKAGE_=losertree _G_CONSTRAINT_=safe _G_LEAVES_CONTAINER_=leavesSlice _G_NODES_CONTAINER_=nodesSlice _G_DEAD_VAL_=t.dead"
//go:generate genny -in=generic_standart.tmpl -pkg=losertree -out=../g_safe_int_standart.go gen "_G_TYPE_=int _G_PACKAGE_=losertree _G_CONSTRAINT_=safe _G_LEAVES_CONTAINER_=leavesSlice _G_NODES_CONTAINER_=nodesSlice"
//go:generate genny -in=generic_maxVal.tmpl -pkg=losertree -out=../g_safe_int_maxVal.go gen "_G_TYPE_=int _G_PACKAGE_=losertree _G_CONSTRAINT_=safe _G_LEAVES_CONTAINER_=leavesPtr _G_NODES_CONTAINER_=nodesPtr"
//go:generate genny -in=generic_safe_adapters.tmpl -pkg=losertree -out=../g_safe_int_adapters.go gen "_G_TYPE_=int _G_PACKAGE_=losertree"

//go:generate genny -in=generic_distinct_float64.tmpl -pkg=losertree -out=../g_distinct_float64.go gen "_G_TYPE_=float64 _G_PACKAGE_=losertree"
//go:generate genny -in=generic_common.tmpl -pkg=losertree -out=../g_common_float64.go gen "_G_TYPE_=float64 _G_PACKAGE_=losertree"

//go:generate genny -in=generic_core.tmpl -pkg=losertree -out=../g_unsafe_float64_core_std.go gen "_G_TYPE_=float64 _G_MV_TYPE_=Float64 _G_PACKAGE_=losertree _G_CONSTRAINT_=!safe _G_LEAVES_CONTAINER_=leavesPtr _G_NODES_CONTAINER_=nodesPtr _G_DEAD_VAL_=deadValFloat64()"
//go:generate genny -in=generic_core.tmpl -pkg=losertree -out=../g_unsafe_float64_core_mv.go gen "_G_TYPE_=float64 _G_MV_TYPE_=MaxValFloat64 _G_PACKAGE_=losertree _G_CONSTRAINT_=!safe _G_LEAVES_CONTAINER_=leavesPtr _G_NODES_CONTAINER_=nodesPtr _G_DEAD_VAL_=t.dead"
//go:generate genny -in=generic_standart.tmpl -pkg=losertree -out=../g_unsafe_float64_standart.go gen "_G_TYPE_=float64 _G_PACKAGE_=losertree _G_CONSTRAINT_=!safe _G_LEAVES_CONTAINER_=leavesPtr _G_NODES_CONTAINER_=nodesPtr"
//go:generate genny -in=generic_maxVal.tmpl -pkg=losertree -out=../g_unsafe_float64.go gen "_G_TYPE_=float64 _G_PACKAGE_=losertree _G_CONSTRAINT_=!safe _G_LEAVES_CONTAINER_=leavesPtr _G_NODES_CONTAINER_=nodesPtr"
//go:generate genny -in=generic_unsafe_adapters.tmpl -pkg=losertree -out=../g_unsafe_float64_adapters.go gen "_G_TYPE_=float64 _G_PACKAGE_=losertree"

//go:generate genny -in=generic_core.tmpl -pkg=losertree -out=../g_safe_float64_core_std.go gen "_G_TYPE_=float64 _G_MV_TYPE_=Float64 _G_PACKAGE_=losertree _G_CONSTRAINT_=safe _G_LEAVES_CONTAINER_=leavesSlice _G_NODES_CONTAINER_=nodesSlice _G_DEAD_VAL_=deadValFloat64()"
//go:generate genny -in=generic_core.tmpl -pkg=losertree -out=../g_safe_float64_core_mv.go gen "_G_TYPE_=float64 _G_MV_TYPE_=MaxValFloat64 _G_PACKAGE_=losertree _G_CONSTRAINT_=safe _G_LEAVES_CONTAINER_=leavesSlice _G_NODES_CONTAINER_=nodesSlice _G_DEAD_VAL_=t.dead"
//go:generate genny -in=generic_standart.tmpl -pkg=losertree -out=../g_safe_float64_standart.go gen "_G_TYPE_=float64 _G_PACKAGE_=losertree _G_CONSTRAINT_=safe _G_LEAVES_CONTAINER_=leavesSlice _G_NODES_CONTAINER_=nodesSlice"
//go:generate genny -in=generic_maxVal.tmpl -pkg=losertree -out=../g_safe_float64.go gen "_G_TYPE_=float64 _G_PACKAGE_=losertree _G_CONSTRAINT_=safe _G_LEAVES_CONTAINER_=leavesPtr _G_NODES_CONTAINER_=nodesPtr"
//go:generate genny -in=generic_safe_adapters.tmpl -pkg=losertree -out=../g_safe_float64_adapters.go gen "_G_TYPE_=float64 _G_PACKAGE_=losertree"
