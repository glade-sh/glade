%dw 2.0
import * from dw::module::Mime
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
["application/json","text/plain; charset=UTF-8","IMAGE/PNG","bad","","text/*"] map ((v) -> t(() -> fromString(v)))
