%dw 2.0
import * from dw::util::Tree
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
[mapLeafValues({a:1,b:[true,null,{x:"v"}],c:[],d:{}},(v,p) -> [v,sizeOf(p)]),mapLeafValues(3,(v,p) -> v+1),mapLeafValues(null,(v,p) -> 1)]
