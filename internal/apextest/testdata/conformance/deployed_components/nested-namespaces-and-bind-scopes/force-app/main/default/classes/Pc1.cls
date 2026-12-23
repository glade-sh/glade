public class Pc1 {
  void m(Set<Object> o) {
    List<Contact> r = [SELECT Id FROM Contact WHERE Id IN :o];
  }
}
