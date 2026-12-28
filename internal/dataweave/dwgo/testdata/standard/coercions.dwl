%dw 2.0
import * from dw::util::Coercions
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
{b:["true","false","True","FALSE","1","0","yes",""," true "] map ((v) -> t(() -> toBoolean(v))),
n:["0","-12.50","+4","1e3"," 1 ","1,000","","abc"] map ((v) -> t(() -> toNumber(v))),
d:["2020-02-29","2021-02-29","invalid"] map ((v) -> t(() -> toDate(v))),
s:[toString(42),toString(true),toString(1.25),toString(23.5,"0.00")],
z:[t(() -> toBoolean(nul)), t(() -> toNumber(nul)), t(() -> toDate(nul)), t(() -> toString(nul))]}
