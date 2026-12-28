%dw 2.0
output application/x-ndjson
---
[{a:"hello",b:3,ok:true},{a:"2",b:null,sub:[1,2],child:{a:"a:b"}}]
