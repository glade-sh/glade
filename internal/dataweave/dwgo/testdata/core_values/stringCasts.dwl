%dw 2.0
import * from dw::core::Periods
import try from dw::Runtime
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
output application/json indent=false
---
["P-1D","P-2Y3M","P1Y-2M","PT-1H-30M","PT-1H30M","PT1H-30M","PT-0.125S","-P1D","P1D","P--2D","P","PT","bogus"] map ((s) -> t(() -> s as Period))
