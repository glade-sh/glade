%dw 2.0
import * from dw::core::Periods
import try from dw::Runtime
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
output application/json indent=false
---
[t(() -> |2024-02-29| + (days(-1) as Period)),t(() -> |2024-02-29T00:00:00Z| - (minutes(-90) as Period)),t(() -> |2024-02-29| + ("P-1Y2M" as Period)),t(() -> |2024-02-29T00:00:00Z| + ("PT-1H30M" as Period))]
