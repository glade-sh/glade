public class Pc6 {
  void m(List<Object> o) {
    List<Contact> r = [SELECT Id FROM Contact WHERE CreatedDate IN :o];
  }
}
