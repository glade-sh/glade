public class Pf3 {
  void m() {
    List<SObject> r = [SELECT toLabel(Owner.Name) w FROM Lead];
  }
}
