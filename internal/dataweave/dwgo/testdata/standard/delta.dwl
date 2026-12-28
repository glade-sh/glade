%dw 2.0
import * from dw::util::Diff
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
[diff([1,2],[1]),diff({a:1},{b:1}),diff({a:1,b:2},{b:2,a:1}),diff([1,2],[3,4]),diff(true,false),diff(null,{}),diff("abc",1),diff({x:{a:2}},{x:{a:3}})]
