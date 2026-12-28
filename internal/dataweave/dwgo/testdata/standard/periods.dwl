%dw 2.0
import * from dw::core::Periods
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
{a:[0,1,-2,14,60,90,0.5,1.75,-1.25] map ((v) -> [t(() -> years(v)),t(() -> months(v)),t(() -> days(v)),t(() -> hours(v)),t(() -> minutes(v)),t(() -> seconds(v))]),
b:[t(() -> days(nul)),t(() -> hours(nul)),t(() -> seconds(nul))]}
