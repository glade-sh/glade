%dw 2.0
import * from dw::core::Periods
import try from dw::Runtime
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
output application/json indent=false
---
[t(() -> years(-2) as Period),t(() -> months(-2) as Period),t(() -> days(-1) as Period),t(() -> hours(-2) as Period),t(() -> minutes(-90) as Period),t(() -> seconds(-1.25) as Period),t(() -> days(2) as Period),t(() -> days(0) as Period)]
