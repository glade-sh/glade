%dw 2.0
import * from dw::core::Numbers
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
{a:[0,1,10,255,-42,2147483648] map ((v) -> [toBinary(v),toHex(v),toRadixNumber(v,36)]),
b:[fromBinary("101"),fromHex("Af"),fromRadixNumber("Z",36),fromRadixNumber("001",2),fromHex("0")],
c:[2,8,10,16,32,36] map ((v) -> [toRadixNumber(42,v),fromRadixNumber("11",v)])}
