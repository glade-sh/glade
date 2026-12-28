%dw 2.0
import * from dw::util::Timer
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
[toMilliseconds(|1970-01-01T00:00:00Z|),toMilliseconds(|1970-01-01T02:00:01.234+02:00|),toMilliseconds(|1969-12-31T23:59:59.999Z|),t(() -> toMilliseconds(nul)),currentMilliseconds()>0]
