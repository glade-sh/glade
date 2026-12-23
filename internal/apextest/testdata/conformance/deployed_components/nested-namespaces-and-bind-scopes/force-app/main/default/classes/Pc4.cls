public class Pc4 {
  void m(Object[] o) {
    List<Contact> r = [SELECT Id FROM Contact WHERE Id IN :o];
  }
}
