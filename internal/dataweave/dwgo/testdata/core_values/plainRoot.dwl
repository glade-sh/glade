%dw 2.0
output application/json indent=false
---
[0,1,2,3,4,0.01,0.2,0.25,99,123456789.0123456789] map ((x) -> sqrt(x))
