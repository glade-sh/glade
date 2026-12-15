@IsTest
private class CaseServiceTest {
  @IsTest
  static void savesCaseStatus() {
    Case ticket = CaseService.createCase('New');
    Assert.isNotNull(ticket.Id);
    Assert.areEqual('New', ticket.Status);
  }
}
