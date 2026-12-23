public class Pf4 {
  void m() {
    List<SObject> r = [SELECT toLabel(Owner.Name) FROM Lead];
  }
}
