@IsTest
private class FinLimitT {
    static void queries() { for (Integer i = 0; i < 101; i++) { Integer n = [SELECT COUNT() FROM Account]; } }
    @IsTest static void limitInCatch() { try { FinRun.fail('first'); } catch (Exception e) { queries(); } finally { throw new IllegalArgumentException('finally ran'); } }
    @IsTest static void limitInCatchSameBody() { try { FinRun.fail('first'); } catch (Exception e) { for (Integer i = 0; i < 101; i++) { Integer n = [SELECT COUNT() FROM Account]; } } finally { throw new IllegalArgumentException('finally ran'); } }
    @IsTest static void limitInTry() { try { queries(); } finally { throw new IllegalArgumentException('finally ran'); } }
    @IsTest static void limitInTryCaught() { try { queries(); } catch (Exception e) { throw new IllegalArgumentException('catch ran'); } finally { throw new IllegalArgumentException('finally ran'); } }
    @IsTest static void limitInTryOwnType() { try { queries(); } catch (System.LimitException e) { throw new IllegalArgumentException('catch ran'); } }
    @IsTest static void limitOuterFinally() { try { try { FinRun.fail('first'); } catch (Exception e) { queries(); } } catch (Exception e) { throw new IllegalArgumentException('outer catch ran'); } finally { throw new IllegalArgumentException('outer finally ran'); } }
    @IsTest static void limitInFinally() { try { FinRun.fail('first'); } catch (Exception e) { FinRun.fail('second'); } finally { queries(); } }
    @IsTest static void dmlLimitInCatch() { try { FinRun.fail('first'); } catch (Exception e) { for (Integer i = 0; i < 151; i++) { Database.setSavepoint(); } } finally { throw new IllegalArgumentException('finally ran'); } }
    @IsTest static void assertInCatch() { try { FinRun.fail('first'); } catch (Exception e) { System.assert(false, 'assert in catch'); } finally { throw new IllegalArgumentException('finally ran'); } }
    @IsTest static void assertInTry() { try { System.assert(false, 'assert in try'); } finally { throw new IllegalArgumentException('finally ran'); } }
    @IsTest static void assertInFinally() { try { FinRun.fail('first'); } catch (Exception e) { FinRun.fail('second'); } finally { System.assert(false, 'assert in finally'); } }
    @IsTest static void thrownOutOfTest() { try { FinRun.fail('first'); } catch (Exception e) { FinRun.fail('second'); } finally { FinRun.add('finally'); } }
    @IsTest static void replacedOutOfTest() { try { FinRun.fail('first'); } catch (Exception e) { FinRun.fail('second'); } finally { FinRun.fail('from finally'); } }
}
