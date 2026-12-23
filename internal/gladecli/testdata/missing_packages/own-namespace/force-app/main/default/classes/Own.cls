public class Own {
  public class Box { public Integer size = 4; }
  public static Integer four() { fern.Own.Box box = new fern.Own.Box(); return box.size; }
  public static List<fern__Thing__c> all() { return [SELECT Id, fern__Code__c FROM fern__Thing__c]; }
}
