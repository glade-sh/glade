public class Pf0 {
  void m() {
    List<SObject> r = [SELECT toLabel(Owner.Name) w FROM Case];
  }
}
