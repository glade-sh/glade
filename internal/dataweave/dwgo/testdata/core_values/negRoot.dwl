%dw 2.0
import * from dw::util::Math
import try from dw::Runtime
output application/json indent=false
---
[try(() -> sqrt(-1)).success,try(() -> dw::Core::sqrt(-1)).success]
