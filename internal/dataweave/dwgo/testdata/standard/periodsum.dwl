%dw 2.0
import * from dw::core::Periods
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
[|2024-02-29|+years(1),|2024-01-31|+months(1),|2024-02-29|+days(-1),|2024-01-31T00:00:00Z|+minutes(-90)]
