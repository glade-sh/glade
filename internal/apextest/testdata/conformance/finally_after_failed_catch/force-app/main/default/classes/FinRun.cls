public class FinRun {
    public static String trail = '';
    public static Integer zero = 0;
    public static Integer kept = 0;
    public static void add(String text) { trail += text + '; '; }
    public static String told(Exception e) { return e.getTypeName() + ' ' + e.getMessage() + (e.getCause() == null ? '' : ' cause ' + e.getCause().getMessage()); }
    public static void fail(String text) { throw new IllegalArgumentException(text); }
    public static Boolean failing() { throw new IllegalArgumentException('second'); }
    public static String failingText() { throw new IllegalArgumentException('second'); }
    public static String value(String text) { add('value ' + text); return text; }
    public static String names() { List<String> all = new List<String>(); for (Account a : [SELECT Name FROM Account ORDER BY Name]) { all.add(a.Name); } return 'rows ' + String.join(all, ','); }
    public static List<String> listChanged() { List<String> all = new List<String>{ 'before' }; try { fail('first'); } catch (Exception e) { return all; } finally { all.add('finally'); } return null; }
    public static void innerFails() { try { fail('first'); } catch (Exception e) { add('catch'); fail('second'); } finally { add('inner finally'); } }

    public static void callInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); fail('second'); } finally { add('finally'); } }
    public static void throwInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); throw new IllegalArgumentException('second'); } finally { add('finally'); } }
    public static void rethrowInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); throw e; } finally { add('finally'); } }
    public static void wrapInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); throw new FinOwnException('wrapped', e); } finally { add('finally'); } }
    public static void divideInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); Integer one = 1 / zero; } finally { add('finally'); } }
    public static void nullInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); String s; s.length(); } finally { add('finally'); } }
    public static void indexInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); Integer i = new List<Integer>()[0]; } finally { add('finally'); } }
    public static void convertInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); Integer i = Integer.valueOf('x'); } finally { add('finally'); } }
    public static void jsonInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); Object o = JSON.deserializeUntyped('{'); } finally { add('finally'); } }
    public static void dmlInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); insert new Account(); } finally { add('finally'); } }
    public static void queryInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); Account a = [SELECT Id FROM Account WHERE Name = 'no such name']; } finally { add('finally'); } }
    public static void constructorInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); Object o = new FinOther('constructor'); } finally { add('finally'); } }
    public static void getterInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); Object o = FinOther.broken; } finally { add('finally'); } }
    public static void deepInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); FinOther.deep(3); } finally { add('finally'); } }
    public static void instanceInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); new FinOther().told(); } finally { add('finally'); } }
    public static void castInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); Object o = 'text'; Integer i = (Integer) o; } finally { add('finally'); } }
    public static void conditionInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); if (failing()) { add('wrong'); } } finally { add('finally'); } }
    public static void argumentInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); add(failingText()); } finally { add('finally'); } }
    public static void assignInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); String s = 'a' + failingText(); add('wrong'); } finally { add('finally'); } }

    public static void tryCall() { try { fail('first'); } finally { add('finally'); } }
    public static void tryThrow() { try { throw new IllegalArgumentException('first'); } finally { add('finally'); } }
    public static void tryDivide() { try { Integer one = 1 / zero; } finally { add('finally'); } }
    public static void tryDml() { try { insert new Account(); } finally { add('finally'); } }
    public static void tryQuery() { try { Account a = [SELECT Id FROM Account WHERE Name = 'no such name']; } finally { add('finally'); } }
    public static void otherCatchCall() { try { fail('first'); } catch (DmlException e) { add('wrong'); } finally { add('finally'); } }
    public static void otherCatchThrow() { try { throw new IllegalArgumentException('first'); } catch (DmlException e) { add('wrong'); } finally { add('finally'); } }
    public static void otherCatchDivide() { try { Integer one = 1 / zero; } catch (DmlException e) { add('wrong'); } finally { add('finally'); } }
    public static void otherCatchNull() { try { String s; s.length(); } catch (DmlException e) { add('wrong'); } finally { add('finally'); } }
    public static void secondClause() { try { fail('first'); } catch (IllegalArgumentException e) { add('catch'); fail('second'); } catch (Exception e) { add('wrong'); } finally { add('finally'); } }
    public static void secondClauseThrow() { try { fail('first'); } catch (IllegalArgumentException e) { add('catch'); throw new IllegalArgumentException('second'); } catch (Exception e) { add('wrong'); } finally { add('finally'); } }
    public static void noFinally() { try { fail('first'); } catch (Exception e) { add('catch'); fail('second'); } add('wrong'); }

    public static void outerCatch() { try { try { fail('first'); } catch (Exception e) { add('catch'); fail('second'); } finally { add('finally'); } add('wrong'); } catch (Exception e) { add('outer ' + told(e)); } add('after'); }
    public static void outerCatchFinally() { try { try { fail('first'); } catch (Exception e) { add('catch'); fail('second'); } finally { add('inner finally'); } } catch (Exception e) { add('outer ' + told(e)); fail('third'); } finally { add('outer finally'); } }
    public static void outerFinallyOnly() { try { try { fail('first'); } finally { add('inner finally'); } } finally { add('outer finally'); } }
    public static void nestedInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); try { fail('second'); } catch (Exception f) { add('inner catch'); fail('third'); } finally { add('inner finally'); } } finally { add('finally'); } }
    public static void nestedInCatchHandled() { try { fail('first'); } catch (Exception e) { add('catch'); try { fail('second'); } catch (Exception f) { add('inner ' + told(f)); } finally { add('inner finally'); } add('goes on ' + told(e)); } finally { add('finally'); } }
    public static void nestedInFinally() { try { fail('first'); } catch (Exception e) { add('catch'); fail('second'); } finally { try { fail('third'); } catch (Exception f) { add('in finally ' + told(f)); } finally { add('inner finally'); } } }
    public static void threeLevels() { try { try { try { fail('first'); } catch (Exception e) { add('c1'); fail('second'); } finally { add('f1'); } } catch (Exception e) { add('c2 ' + e.getMessage()); fail('third'); } finally { add('f2'); } } catch (Exception e) { add('c3 ' + e.getMessage()); fail('fourth'); } finally { add('f3'); } }
    public static void acrossMethods() { try { innerFails(); } catch (Exception e) { add('outer ' + told(e)); fail('third'); } finally { add('outer finally'); } }

    public static void finallyThrowsAfterGood() { try { add('try'); } finally { add('finally'); throw new IllegalArgumentException('from finally'); } }
    public static void finallyThrowsAfterTry() { try { fail('first'); } finally { add('finally'); throw new IllegalArgumentException('from finally'); } }
    public static void finallyCallsAfterTry() { try { fail('first'); } finally { add('finally'); fail('from finally'); } }
    public static void finallyThrowsAfterCatch() { try { fail('first'); } catch (Exception e) { add('catch'); } finally { add('finally'); throw new IllegalArgumentException('from finally'); } }
    public static void finallyThrowsAfterCallInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); fail('second'); } finally { add('finally'); throw new IllegalArgumentException('from finally'); } }
    public static void finallyThrowsAfterThrowInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); throw new IllegalArgumentException('second'); } finally { add('finally'); throw new IllegalArgumentException('from finally'); } }
    public static void finallyCallsAfterCallInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); fail('second'); } finally { add('finally'); fail('from finally'); } }
    public static void finallyDividesAfterCallInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); fail('second'); } finally { add('finally'); Integer one = 1 / zero; add('wrong'); } }
    public static String finallyFailsAfterReturn() { try { return 'try'; } finally { add('finally'); fail('from finally'); } }
    public static String finallyFailsAfterReturnInCatch() { try { fail('first'); } catch (Exception e) { return 'catch'; } finally { add('finally'); fail('from finally'); } return 'end'; }

    public static String returnInTry() { try { return value('try'); } finally { add('finally'); } }
    public static String returnInCatch() { try { fail('first'); } catch (Exception e) { return value('catch'); } finally { add('finally'); } return 'end'; }
    public static String returnChanged() { String s = 'before'; try { fail('first'); } catch (Exception e) { return s; } finally { s = 'changed'; add('finally'); } return 'end'; }
    public static String returnListChanged() { return String.join(listChanged(), ','); }
    public static String returnFailsInTry() { try { return failingText(); } finally { add('finally'); } }
    public static String returnFailsInTryCaught() { try { return failingText(); } catch (Exception e) { add('catch ' + told(e)); } finally { add('finally'); } return 'end'; }
    public static String returnFailsInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); return failingText(); } finally { add('finally'); } return 'end'; }
    public static String returnDividesInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); return String.valueOf(1 / zero); } finally { add('finally'); } return 'end'; }
    public static void returnVoidInCatch() { try { fail('first'); } catch (Exception e) { add('catch'); return; } finally { add('finally'); } add('wrong'); }

    public static void breakInCatch() { for (Integer i = 0; i < 3; i++) { try { fail('x'); } catch (Exception e) { add('catch' + i); break; } finally { add('finally' + i); } } add('after'); }
    public static void continueInCatch() { for (Integer i = 0; i < 2; i++) { try { fail('x'); } catch (Exception e) { add('catch' + i); continue; } finally { add('finally' + i); } add('wrong'); } add('after'); }
    public static void breakInTry() { for (Integer i = 0; i < 3; i++) { try { add('try' + i); break; } finally { add('finally' + i); } } add('after'); }
    public static void continueInWhile() { Integer i = 0; while (i < 2) { i++; try { fail('x'); } catch (Exception e) { continue; } finally { add('finally' + i); } } add('after'); }
    public static void callInCatchInLoop() { for (Integer i = 0; i < 3; i++) { try { fail('x'); } catch (Exception e) { add('catch' + i); fail('second' + i); } finally { add('finally' + i); } } add('wrong'); }
    public static void callInCatchForEach() { for (String s : new List<String>{ 'a', 'b' }) { try { fail('x'); } catch (Exception e) { add('catch ' + s); fail('second ' + s); } finally { add('finally ' + s); } } }
    public static void loopOutside() { for (Integer i = 0; i < 2; i++) { try { try { fail('x'); } catch (Exception e) { fail('second' + i); } finally { add('finally' + i); } } catch (Exception e) { add('outer ' + e.getMessage()); } } add('after'); }

    public static void dmlInFinally() { try { try { fail('first'); } catch (Exception e) { insert new Account(Name = 'from catch'); fail('second'); } finally { insert new Account(Name = 'from finally'); } } catch (Exception e) { add('outer ' + e.getMessage()); } add(names()); }
    public static void dmlInFinallyAfterDmlFails() { try { try { fail('first'); } catch (Exception e) { insert new Account(); } finally { insert new Account(Name = 'after dml'); } } catch (Exception e) { add('outer ' + e.getTypeName()); } add(names()); }
    public static void staticInFinally() { kept = 0; try { try { fail('first'); } catch (Exception e) { kept = 1; fail('second'); } finally { kept = kept + 10; } } catch (Exception e) { add('outer ' + e.getMessage()); } add('kept ' + kept); }
    public static void localInFinally() { Integer n = 0; try { try { fail('first'); } catch (Exception e) { n = 1; fail('second'); } finally { n = n + 10; } } catch (Exception e) { add('outer ' + e.getMessage()); } add('local ' + n); }
    public static void rollbackInFinally() { Savepoint sp = Database.setSavepoint(); try { try { insert new Account(Name = 'undone'); fail('first'); } catch (Exception e) { fail('second'); } finally { Database.rollback(sp); } } catch (Exception e) { add('outer ' + e.getMessage()); } add(names()); }
    public static void queriesInFinally() { Integer before = Limits.getQueries(); try { try { fail('first'); } catch (Exception e) { fail('second'); } finally { Integer n = [SELECT COUNT() FROM Account]; } } catch (Exception e) { add('outer ' + e.getMessage()); } add('queries ' + (Limits.getQueries() - before)); }
}
