%dw 2.0
import * from dw::core::Dates
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
[atBeginningOfDay(|2024-02-22T10:02:03|),atBeginningOfWeek(|2024-02-22T10:02:03|),atBeginningOfHour(|2024-02-22T10:02:03|)]
