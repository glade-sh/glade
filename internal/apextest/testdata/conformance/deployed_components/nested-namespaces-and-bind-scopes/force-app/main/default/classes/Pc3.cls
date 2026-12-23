public class Pc3 {
  void m(List<Object> o) {
    List<Contact> r = [SELECT Id FROM Contact WHERE Name = :o];
  }
}
