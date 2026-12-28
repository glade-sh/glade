%dw 2.0
import * from dw::core::Dates
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
{a: [date({year:2024,month:2,day:29}),date({year:1999,month:12,day:31})],
b: [|2024-02-29|,|2023-01-01|,|2024-01-01|,|2024-03-02|] map ((v) -> [atBeginningOfWeek(v), atBeginningOfMonth(v), atBeginningOfYear(v)]),
c: [|2024-02-29T17:18:19.123Z|,|2023-01-01T00:00:00-08:00|] map ((v) -> [atBeginningOfHour(v),atBeginningOfDay(v),atBeginningOfMonth(v),atBeginningOfWeek(v),atBeginningOfYear(v)]),
d: [t(() -> date({year:2023,month:2,day:29})), t(() -> date({year:2020,month:13,day:1})), t(() -> atBeginningOfMonth(nul))]}
