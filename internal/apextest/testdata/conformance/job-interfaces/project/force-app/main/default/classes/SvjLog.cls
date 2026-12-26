public class SvjLog {
  public static List<String> seen = new List<String>();
  public static void ran(String s) { seen.add(s); }
  static String why(Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
  public static void queue(Object o) { try { Id i = System.enqueueJob((Queueable) o); seen.add('sent ' + (i != null)); } catch (Exception e) { seen.add(why(e)); } }
  public static void batch(Object o) { try { Id i = Database.executeBatch((Database.Batchable<SObject>) o, 5); seen.add('sent ' + (i != null)); } catch (Exception e) { seen.add(why(e)); } }
  public static void sched(Object o) { try { Id i = System.schedule('svj', '0 0 0 1 1 ? 2050', (Schedulable) o); seen.add('sent ' + (i != null)); } catch (Exception e) { seen.add(why(e)); } }
  public static void later(Object o) { try { Id i = System.scheduleBatch((Database.Batchable<SObject>) o, 'svj', 5); seen.add('sent ' + (i != null)); } catch (Exception e) { seen.add(why(e)); } }
  public static void fin(Object o) { try { System.attachFinalizer((Finalizer) o); seen.add('attached'); } catch (Exception e) { seen.add(why(e)); } }
  public static void finish() {
    seen.add('used ' + Limits.getQueueableJobs() + ' ' + Limits.getDmlStatements() + ' jobs ' + [SELECT COUNT() FROM AsyncApexJob] + ' crons ' + [SELECT COUNT() FROM CronTrigger WHERE CronJobDetail.Name = 'svj']);
    try { Test.stopTest(); } catch (Exception e) { seen.add('stop ' + why(e)); }
    System.assert(false, String.join(seen, ' / '));
  }
}
