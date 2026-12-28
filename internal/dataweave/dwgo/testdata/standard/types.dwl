%dw 2.0
import * from dw::core::Types
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
{s:[isStringType(String),isStringType(Number)],n:[isNumberType(Number),isNumberType(Boolean)],b:[isBooleanType(Boolean),isBooleanType(Null)],
o:[isObjectType(Object),isObjectType(Array)],a:[isArrayType(Array),isArrayType(Object)],z:[isNullType(Null),isNullType(String)],d:[isDateType(Date),isDateTimeType(DateTime),isTimeType(Time)]}
