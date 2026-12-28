%dw 2.0
import * from dw::util::Math
var root = sqrt
output application/json indent=false
---
[root(2),root(3),root(0.25),root(144)]
