@IsTest private class ReferencesTest {
  @IsTest static void variables() {
    System.assertEquals(2, Variables.parameter(new List<String>{ 'a', 'b' }));
    System.assertEquals(3, Variables.loop(new List<String>{ 'a', 'bc' }));
    System.assertEquals('x', Variables.caught());
    System.assertEquals('bb', Fields.read());
    System.assertEquals(1, new Fields.Counter().count());
  }
  @IsTest static void switches() {
    System.assertEquals(1, Switches.top(nslib.Dir.UP));
    System.assertEquals(2, Switches.top(nslib.Dir.DOWN));
    System.assertEquals(1, Switches.nested(nslib.Tool.Mode.ON));
    System.assertEquals(2, Switches.nested(nslib.Tool.Mode.OFF));
    System.assert(Switches.isUp(nslib.Dir.UP));
    System.assertEquals('UP', nslib.Dir.UP.name());
  }
  @IsTest static void values() { System.assertEquals(2, nslib.Dir.values().size()); }
}
