%dw 2.0
import * from dw::util::Tree
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
mapLeafValues({x:[1,null],z:true},(v,p)->p)
