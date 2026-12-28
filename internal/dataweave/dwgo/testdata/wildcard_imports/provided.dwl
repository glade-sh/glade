%dw 2.0
import * from Exports
input payload application/json
output application/json indent=false
---
if (payload == null) 0 else [exp(2),fromString("a"),(1 combine 2)]
