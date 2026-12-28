%dw 2.0
output application/yaml
---
{a:["true","false","yes","null","42","-1","1.2","2023-01-01","a: b","a#b","a #b"," a","hello!","é","a\nb"],"strange key": [[],{},[1,2]],empty:null}
