%dw 2.0
import * from dw::util::Math
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
{a:[0,1,-1,0.5] map ((v) -> [acos(v),asin(v),atan(v),cos(v),sin(v),tan(v)]),b:[sqrt(0),sqrt(4),sqrt(2)],c:[decimalAdd(0.1,0.2),decimalSubtract(3.1,2),decimalMultiply(-5,0.3),decimalDivide(1,4),decimalPow(3,2),decimalDivide(1,3)]}
