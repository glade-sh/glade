public class Pf5 {
  void m() {
    List<SObject> r = [SELECT toLabel(What.Name) w FROM Task];
  }
}
