%dw 2.0
import * from dw::core::Numbers
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
[fromHex("-a"),fromHex("+A"),fromBinary("-101"),fromRadixNumber("-z",36)]
