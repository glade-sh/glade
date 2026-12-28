%dw 2.0
import sqrt as root from dw::Core
output application/json indent=false
---
[root(2),root(3),root(0.01),root(144)]
