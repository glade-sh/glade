public class Pf1 {
  void m() {
    List<SObject> r = [SELECT toLabel(Owner.Name) FROM Case];
  }
}
