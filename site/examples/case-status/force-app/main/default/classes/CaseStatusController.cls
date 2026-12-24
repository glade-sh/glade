public with sharing class CaseStatusController {
  public String savedStatus { get; private set; }

  public void create() {
    savedStatus = createCase();
  }

  @AuraEnabled
  public static String createCase() {
    return CaseService.createCase('New').Status;
  }
}
