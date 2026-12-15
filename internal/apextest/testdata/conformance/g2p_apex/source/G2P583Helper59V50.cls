public class G2P583Helper59V50 { public static String resolve(String ns,String key) { Type found=Type.forName(ns,key); return found==null?'null':found.getName(); } }
