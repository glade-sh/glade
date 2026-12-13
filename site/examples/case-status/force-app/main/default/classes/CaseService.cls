public class CaseService {
  public static Case createCase(String status) {
    Case ticket = new Case(Subject = 'Login help', Status = status, Origin = 'Web');
    insert ticket;
    return [SELECT Id, Status FROM Case WHERE Id = :ticket.Id LIMIT 1];
  }
}
