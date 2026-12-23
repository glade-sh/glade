public class Pc0 {
  void m(List<Object> o) {
    List<Contact> r = [SELECT Id FROM Contact WHERE Id IN :o];
  }
}
