public class Pc2 {
  void m(List<Object> o) {
    List<Contact> r = [SELECT Id FROM Contact WHERE Name IN :o];
  }
}
