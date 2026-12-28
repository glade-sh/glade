%dw 2.0
import * from dw::util::Coercions
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
[t(() -> toNumber(" -1")),t(() -> toDate("2001-01-01")), toString(2.5,"0.00")]
