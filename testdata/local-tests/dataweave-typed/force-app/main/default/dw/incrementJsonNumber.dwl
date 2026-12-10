%dw 2.0
input payload application/json
output text/plain
---
(payload.value as Number) + 1
