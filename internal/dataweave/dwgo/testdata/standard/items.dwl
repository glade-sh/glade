%dw 2.0
import * from dw::module::Multipart
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
[field({name:"key",value:123,mime:"application/json",fileName:"f.json"}),field("n","s","text/plain")]
