%dw 2.0
import * from dw::module::Mime
import * from Exports
input payload application/json
output application/json indent=false
---
if (payload == null) 0 else fromString("text/plain")
