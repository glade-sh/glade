%dw 2.0
import * from dw::core::URL
import * from dw::Runtime
output application/json indent=false
var ascii = " !\"#\$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~"
var wide = "é€😀\t\n"
var reserved = "%23%24%26%2B%2C%2F%3A%3B%3D%3F%40%41%20%2b%2f+%25%c3%a9"
var nul = read("null", "application/json")
var str = read("\"abc\"", "application/json")
var key2 = read("\"key\"", "application/json")
var num = read("12", "application/json")
var boo = read("true", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
{a: encodeURI(ascii), c: encodeURIComponent(ascii), w: encodeURI(wide), wc: encodeURIComponent(wide),
 d: decodeURI(reserved), dc: decodeURIComponent(reserved), e: [encodeURI(""), decodeURI("")],
 n: [t(() -> encodeURI(nul)), t(() -> encodeURIComponent(nul)), t(() -> decodeURI(nul)), t(() -> decodeURIComponent(nul))],
 sur: [encodeURI(read("\"\\ud83d\\ude00\"", "application/json")), encodeURIComponent(read("\"a\\ud83d\\ude00b\"", "application/json")), decodeURIComponent("%F0%9F%98%80")],
 mal: ["%E2%82", "%ff%fe", "%C3%28", "%ED%A0%80", "%E2%28%A1", "%F0%9F%98", "%C3%41", "%+1", "%-1"] map ((x) -> t(() -> decodeURIComponent(x))),
 num: [t(() -> encodeURI(num)), t(() -> encodeURIComponent(boo))],
 bad: [t(() -> decodeURI("%zz")), t(() -> decodeURIComponent("%")), t(() -> decodeURIComponent("%C3")), t(() -> decodeURI("%ff"))]}
