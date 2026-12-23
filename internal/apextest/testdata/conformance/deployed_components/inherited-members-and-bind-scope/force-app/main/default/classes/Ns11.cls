public class Ns11 {
  public void m() {
    List<SObject> o = [SELECT toLabel(LanguageLocaleKey) z FROM User];
  }
}
