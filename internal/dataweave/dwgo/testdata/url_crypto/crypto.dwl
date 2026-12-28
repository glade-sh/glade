%dw 2.0
import * from dw::Crypto
import toBase64 from dw::core::Binaries
import * from dw::Runtime
output application/json indent=false
var data = "abc é€" as Binary
var key = "key" as Binary
var nul = read("null", "application/json")
var str = read("\"abc\"", "application/json")
var key2 = read("\"key\"", "application/json")
var num = read("12", "application/json")
var boo = read("true", "application/json")
fun t(f) = try(f) match { case r if r.success -> ["ok", r.result] else -> ["err", "x"] }
---
{md5: MD5(data), sha1: SHA1(data), e: [MD5("" as Binary), SHA1("" as Binary)],
 h: toBase64(hashWith(data)),
 hs: ["MD2","MD5","SHA-1","SHA-224","SHA-256","SHA-384","SHA-512","sha-256","SHA256","SHA-512/256","SHA3-256","none"] map ((a) -> t(() -> toBase64(hashWith(data, a)))),
 hb: toBase64(HMACBinary(key, data)),
 hbs: ["HmacSHA1","HmacSHA256","HmacSHA384","HmacSHA512","HmacMD5","HmacSHA224","hmacsha256","HMACSHA1","SHA-256","none"] map ((a) -> t(() -> toBase64(HMACBinary(key, data, a)))),
 hw: ["HmacSHA1","HmacSHA256","none"] map ((a) -> t(() -> HMACWith(key, data, a))),
 st: [t(() -> MD5(str)), t(() -> SHA1(str)), t(() -> toBase64(hashWith(str))), t(() -> HMACWith(key2, str, "HmacSHA1"))],
 nl: [t(() -> MD5(nul)), t(() -> SHA1(nul))],
 lz: [MD5("363" as Binary), HMACWith(key, "290" as Binary, "HmacSHA1"), SHA1("290" as Binary)],
 types: [t(() -> MD5(num)), t(() -> MD5(boo)), t(() -> toBase64(hashWith(num))), t(() -> HMACWith(num, str, "HmacSHA1"))],
 more: ["SHA", "SHA1", "SHA-512/224", "SHA3-512", "sha1", "md5"] map ((a) -> t(() -> toBase64(hashWith(data, a)))),
 ek: t(() -> toBase64(HMACBinary("" as Binary, data)))}
