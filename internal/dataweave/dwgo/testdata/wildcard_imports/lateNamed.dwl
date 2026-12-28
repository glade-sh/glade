%dw 2.0
import * from dw::module::Mime
import fromString from Exports
output application/json indent=false
---
fromString("text/plain") is String
