@IsTest private class CxMr {
 static void rows(Integer n) { List<Account> a = new List<Account>(); for (Integer i = 0; i < n; i++) a.add(new Account(Name = 'cx' + i)); insert a; }
 static String t(Exception e) { return e.getTypeName() + ' ' + e.getMessage(); }
 static void go(Integer n) { rows(n); List<String> o = new List<String>();
  try { String s = [SELECT Name FROM Account WHERE Name LIKE 'cx%']?.Name; o.add('safe=' + s); } catch (Exception e) { o.add('safe=' + t(e)); }
  try { Id s = [SELECT Name FROM Account WHERE Name LIKE 'cx%']?.Id; o.add('safeId=' + (s != null)); } catch (Exception e) { o.add('safeId=' + t(e)); }
  try { String s = [SELECT Name FROM Account WHERE Name LIKE 'cx%'].Name; o.add('plain=' + s); } catch (Exception e) { o.add('plain=' + t(e)); }
  try { String s = [SELECT Name FROM Account WHERE Name LIKE 'cx%']?.Name?.toUpperCase(); o.add('chain=' + s); } catch (Exception e) { o.add('chain=' + t(e)); }
  try { String s = [SELECT Owner.Name FROM Account WHERE Name LIKE 'cx%']?.Owner?.Name; o.add('rel=' + (s != null)); } catch (Exception e) { o.add('rel=' + t(e)); }
  System.assert(false, 'CX|\n' + String.join(o, '\n')); }
 @IsTest static void none() { go(0); }
 @IsTest static void one() { go(1); }
 @IsTest static void two() { go(2); }
}
