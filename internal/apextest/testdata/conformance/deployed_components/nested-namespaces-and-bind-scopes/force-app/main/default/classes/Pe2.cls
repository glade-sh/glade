public class Pe2 {
  void m() {
    List<Account> r = [SELECT Id FROM Account WHERE Id IN :Pholder.names];
  }
}
