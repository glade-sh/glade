public class Ns09 {
  public void m() {
    List<SObject> o = [SELECT toLabel(MailingCountry) z FROM Contact];
  }
}
