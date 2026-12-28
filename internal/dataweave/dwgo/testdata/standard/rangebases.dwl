%dw 2.0
import * from dw::core::Numbers
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
[0,1,2,36,37,-2] map ((v) -> toRadixNumber(41,v))
