public class Pc5 {
  void m(List<List<Id>> o) {
    List<Contact> r = [SELECT Id FROM Contact WHERE Id IN :o];
  }
}
