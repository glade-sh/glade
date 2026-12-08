@isTest
private class OptionalQueryParameterTest {
  private static String appendPair(String base, String name, String value) {
    return base + '?' + name + '=' + value;
  }

  private static String withOptionalPair(String base, String name, String value) {
    if (name != null && value != null) {
      return appendPair(base, name, value);
    }
    return base;
  }

  @isTest static void nullPair() {
    String base = URL.getOrgDomainUrl().toExternalForm() + '/s/example';
    String name = null;
    String value = null;
    System.assertEquals(base + '?null=null', appendPair(base, name, value));
    System.assertEquals(base, withOptionalPair(base, name, value));
  }

  @isTest static void populatedPair() {
    String base = URL.getOrgDomainUrl().toExternalForm() + '/s/example';
    String expected = base + '?view=summary';
    System.assertEquals(expected, appendPair(base, 'view', 'summary'));
    System.assertEquals(expected, withOptionalPair(base, 'view', 'summary'));
  }
}
