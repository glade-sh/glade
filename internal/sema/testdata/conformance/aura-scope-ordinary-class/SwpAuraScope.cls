public class SwpAuraScope {
  @AuraEnabled(cacheable=true scope='global')
  public static String scoped() { return 'SCOPED'; }
}
