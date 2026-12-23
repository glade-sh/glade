public class Pf2 {
  void m() {
    List<SObject> r = [SELECT toLabel(Account.Name) w FROM Case];
  }
}
