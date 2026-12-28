%dw 2.0
import * from Exports
import fromString from dw::module::Mime
output application/json indent=false
---
fromString("text/plain") is String
