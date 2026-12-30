@IsTest private class EcTest {
    static String pack(String s) { String o = ''; Integer i = 0; while (i < s.length()) { String c = s.substring(i, i + 1); Integer j = i; while (j < s.length() && s.substring(j, j + 1) == c && (c == 'x' || c == 'y' || c == 'L')) j++; if (j - i >= 5) { o += '<' + c + '*' + (j - i) + '>'; i = j; } else { o += c; i++; } } return o; }
    static String tell(String m) { Integer d = m.indexOf('...'), t = m.indexOf('CANNOT_EXECUTE_FLOW_TRIGGER:'); return 'length ' + m.length() + ', CANNOT at ' + t + ', after it ' + (t < 0 ? 0 : m.length() - t) + ', dots at ' + d + (d < 0 ? '' : ', from CANNOT to the dots ' + (d - t) + ', behind the dots ' + (m.length() - d - 3)) + ' {' + pack(m) + '}'; }
    static void go(String k, Integer n) { EcRow__c r = new EcRow__c(Name = 'r', Kind__c = k, Src__c = 'x'.repeat(n - 200) + 'y'.repeat(200)); Database.SaveResult s = Database.insert(r, false); String a = s.isSuccess() ? 'saved' : tell(s.getErrors()[0].getMessage()); String b = 'saved'; try { insert new EcRow__c(Name = 'r', Kind__c = k, Src__c = r.Src__c); } catch (DmlException e) { b = 'getMessage length ' + e.getMessage().length() + ', getDmlMessage ' + (e.getDmlMessage(0) == s.getErrors()[0].getMessage() ? 'the same as the error' : tell(e.getDmlMessage(0))); } System.assert(false, 'OBS ' + a + ' | ' + b); }
    @IsTest static void short_62_n1010() { go('short_62', 1010); }
    @IsTest static void short_62_n1250() { go('short_62', 1250); }
    @IsTest static void short_62_n3000() { go('short_62', 3000); }
    @IsTest static void short_62_n20000() { go('short_62', 20000); }
    @IsTest static void short_67_n1010() { go('short_67', 1010); }
    @IsTest static void short_67_n1250() { go('short_67', 1250); }
    @IsTest static void short_67_n3000() { go('short_67', 3000); }
    @IsTest static void short_67_n20000() { go('short_67', 20000); }
    @IsTest static void long_62_n1010() { go('long_62', 1010); }
    @IsTest static void long_62_n1250() { go('long_62', 1250); }
    @IsTest static void long_62_n3000() { go('long_62', 3000); }
    @IsTest static void long_62_n20000() { go('long_62', 20000); }
    @IsTest static void long_67_n1010() { go('long_67', 1010); }
    @IsTest static void long_67_n1250() { go('long_67', 1250); }
    @IsTest static void long_67_n3000() { go('long_67', 3000); }
    @IsTest static void long_67_n20000() { go('long_67', 20000); }
}
