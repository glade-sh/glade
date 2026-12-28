%dw 2.0
import * from dw::module::Mime
fun fromString(x) = x
output application/json indent=false
---
fromString("text/plain")
