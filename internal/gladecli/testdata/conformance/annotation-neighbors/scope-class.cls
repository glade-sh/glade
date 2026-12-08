public class Probe {
  @AuraEnabled(scope='global') public static String scoped() { return 'ok'; }
}
