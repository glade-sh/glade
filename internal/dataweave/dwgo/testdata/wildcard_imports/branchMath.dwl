%dw 2.0
import * from Helpers
import * from dw::util::Math
input payload application/json
output application/json indent=false
---
if (payload == null) 0 else exp(1)
