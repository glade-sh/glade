%dw 2.0
import fromString from dw::module::Mime
import * from Exports
output application/json indent=false
---
fromString("text/plain") is String
