%dw 2.0
import * from dw::core::Types
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
[isArrayType(typeOf([1])),isBooleanType(typeOf(1)),isDateType(typeOf(|2020-02-29|)),isNumberType(typeOf(1.5))]
