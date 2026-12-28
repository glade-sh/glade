%dw 2.0
import * from dw::util::Diff
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
[diff([], [1,2]),diff({}, {a:1}),diff(1, [1]), diff({a:false,b:1},{a:true,b:2}),diff({a:1},{a:1,b:2}),diff({"odd key":1},{"odd key":2})]
