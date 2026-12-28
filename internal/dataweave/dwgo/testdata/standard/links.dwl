%dw 2.0
import * from dw::core::URL
import try from dw::Runtime
output application/json indent=false
var nul = read("null", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
{a:["https://example.org:8443/a+b?q=hi%20there&n=2#test","https://example.org","/foo?q=a+b","relative","","mailto:test", "http://[::1]/x"] map ((v) -> parseURI(v)),
b:[compose(["/","/end"],["a b+c"]),compose(["a","b","c"],["/","é"]),compose(["base"],[])]}
