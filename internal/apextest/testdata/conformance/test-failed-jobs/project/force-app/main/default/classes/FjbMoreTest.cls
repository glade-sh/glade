@IsTest private class FjbMoreTest {
  @IsTest static void stateStartSave() { FjbLog.begin(); FjbLog.plan('v1.start', 'save,raise'); FjbLog.plan('v1.finish', 'note'); Test.startTest(); FjbLog.go('v1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void stateStartMany() { FjbLog.begin(); FjbLog.plan('v1.start', 'save,edit,drop,trig,raise'); FjbLog.plan('v1.finish', 'note'); Test.startTest(); FjbLog.go('v1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void stateStartLater() { FjbLog.begin(); FjbLog.plan('v1.start', 'later,raise'); FjbLog.plan('v1.finish', 'note'); Test.startTest(); FjbLog.go('v1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void stateStartDeliver() { FjbLog.begin(); FjbLog.plan('v1.start', 'save,raise'); FjbLog.plan('v1.finish', 'note'); Test.startTest(); FjbLog.go('v1', 'note'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void stateStartLate() { FjbLog.begin(); FjbLog.plan('v1.start', 'save,raise'); FjbLog.plan('v1.finish', 'note'); Test.startTest(); FjbLog.go('v1', 'note'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void stateStartFine() { FjbLog.begin(); FjbLog.plan('v1.start', 'save,jobs,read'); FjbLog.plan('v1.finish', 'note'); Test.startTest(); FjbLog.go('v1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void stateExecuteSave() { FjbLog.begin(); FjbLog.plan('v1.finish', 'note'); Test.startTest(); FjbLog.go('v1', 'save,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void stateExecuteMany() { FjbLog.begin(); FjbLog.plan('v1.finish', 'note'); Test.startTest(); FjbLog.go('v1', 'save,edit,drop,trig,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void stateExecuteLater() { FjbLog.begin(); FjbLog.plan('v1.finish', 'note'); Test.startTest(); FjbLog.go('v1', 'later,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void stateExecuteDeliver() { FjbLog.begin(); FjbLog.plan('v1.finish', 'note'); Test.startTest(); FjbLog.go('v1', 'save,raise'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void stateExecuteLate() { FjbLog.begin(); FjbLog.plan('v1.finish', 'note'); Test.startTest(); FjbLog.go('v1', 'save,raise'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void stateExecuteFine() { FjbLog.begin(); FjbLog.plan('v1.finish', 'note'); Test.startTest(); FjbLog.go('v1', 'save,jobs,read'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void stateFinishSave() { FjbLog.begin(); FjbLog.plan('v1.finish', 'save,raise'); Test.startTest(); FjbLog.go('v1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void stateFinishMany() { FjbLog.begin(); FjbLog.plan('v1.finish', 'save,edit,drop,trig,raise'); Test.startTest(); FjbLog.go('v1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void stateFinishLater() { FjbLog.begin(); FjbLog.plan('v1.finish', 'later,raise'); Test.startTest(); FjbLog.go('v1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void stateFinishDeliver() { FjbLog.begin(); FjbLog.plan('v1.finish', 'save,raise'); Test.startTest(); FjbLog.go('v1', 'save'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void stateFinishLate() { FjbLog.begin(); FjbLog.plan('v1.finish', 'save,raise'); Test.startTest(); FjbLog.go('v1', 'save'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void stateFinishFine() { FjbLog.begin(); FjbLog.plan('v1.finish', 'save,jobs,read'); Test.startTest(); FjbLog.go('v1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void locatorStartSave() { FjbLog.begin(); FjbLog.plan('l1.start', 'save,raise'); FjbLog.plan('l1.finish', 'note'); Test.startTest(); FjbLog.go('l1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void locatorStartMany() { FjbLog.begin(); FjbLog.plan('l1.start', 'save,edit,drop,trig,raise'); FjbLog.plan('l1.finish', 'note'); Test.startTest(); FjbLog.go('l1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void locatorStartLater() { FjbLog.begin(); FjbLog.plan('l1.start', 'later,raise'); FjbLog.plan('l1.finish', 'note'); Test.startTest(); FjbLog.go('l1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void locatorStartDeliver() { FjbLog.begin(); FjbLog.plan('l1.start', 'save,raise'); FjbLog.plan('l1.finish', 'note'); Test.startTest(); FjbLog.go('l1', 'note'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void locatorStartLate() { FjbLog.begin(); FjbLog.plan('l1.start', 'save,raise'); FjbLog.plan('l1.finish', 'note'); Test.startTest(); FjbLog.go('l1', 'note'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void locatorStartFine() { FjbLog.begin(); FjbLog.plan('l1.start', 'save,jobs,read'); FjbLog.plan('l1.finish', 'note'); Test.startTest(); FjbLog.go('l1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void locatorExecuteSave() { FjbLog.begin(); FjbLog.plan('l1.finish', 'note'); Test.startTest(); FjbLog.go('l1', 'save,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void locatorExecuteMany() { FjbLog.begin(); FjbLog.plan('l1.finish', 'note'); Test.startTest(); FjbLog.go('l1', 'save,edit,drop,trig,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void locatorExecuteLater() { FjbLog.begin(); FjbLog.plan('l1.finish', 'note'); Test.startTest(); FjbLog.go('l1', 'later,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void locatorExecuteDeliver() { FjbLog.begin(); FjbLog.plan('l1.finish', 'note'); Test.startTest(); FjbLog.go('l1', 'save,raise'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void locatorExecuteLate() { FjbLog.begin(); FjbLog.plan('l1.finish', 'note'); Test.startTest(); FjbLog.go('l1', 'save,raise'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void locatorExecuteFine() { FjbLog.begin(); FjbLog.plan('l1.finish', 'note'); Test.startTest(); FjbLog.go('l1', 'save,jobs,read'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void locatorFinishSave() { FjbLog.begin(); FjbLog.plan('l1.finish', 'save,raise'); Test.startTest(); FjbLog.go('l1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void locatorFinishMany() { FjbLog.begin(); FjbLog.plan('l1.finish', 'save,edit,drop,trig,raise'); Test.startTest(); FjbLog.go('l1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void locatorFinishLater() { FjbLog.begin(); FjbLog.plan('l1.finish', 'later,raise'); Test.startTest(); FjbLog.go('l1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void locatorFinishDeliver() { FjbLog.begin(); FjbLog.plan('l1.finish', 'save,raise'); Test.startTest(); FjbLog.go('l1', 'save'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void locatorFinishLate() { FjbLog.begin(); FjbLog.plan('l1.finish', 'save,raise'); Test.startTest(); FjbLog.go('l1', 'save'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void locatorFinishFine() { FjbLog.begin(); FjbLog.plan('l1.finish', 'save,jobs,read'); Test.startTest(); FjbLog.go('l1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void faultStartSave() { FjbLog.begin(); FjbLog.plan('r1.start', 'save,raise'); FjbLog.plan('r1.finish', 'note'); Test.startTest(); FjbLog.go('r1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void faultStartMany() { FjbLog.begin(); FjbLog.plan('r1.start', 'save,edit,drop,trig,raise'); FjbLog.plan('r1.finish', 'note'); Test.startTest(); FjbLog.go('r1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void faultStartLater() { FjbLog.begin(); FjbLog.plan('r1.start', 'later,raise'); FjbLog.plan('r1.finish', 'note'); Test.startTest(); FjbLog.go('r1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void faultStartDeliver() { FjbLog.begin(); FjbLog.plan('r1.start', 'save,raise'); FjbLog.plan('r1.finish', 'note'); Test.startTest(); FjbLog.go('r1', 'note'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void faultStartLate() { FjbLog.begin(); FjbLog.plan('r1.start', 'save,raise'); FjbLog.plan('r1.finish', 'note'); Test.startTest(); FjbLog.go('r1', 'note'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void faultStartFine() { FjbLog.begin(); FjbLog.plan('r1.start', 'save,jobs,read'); FjbLog.plan('r1.finish', 'note'); Test.startTest(); FjbLog.go('r1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void faultExecuteSave() { FjbLog.begin(); FjbLog.plan('r1.finish', 'note'); Test.startTest(); FjbLog.go('r1', 'save,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void faultExecuteMany() { FjbLog.begin(); FjbLog.plan('r1.finish', 'note'); Test.startTest(); FjbLog.go('r1', 'save,edit,drop,trig,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void faultExecuteLater() { FjbLog.begin(); FjbLog.plan('r1.finish', 'note'); Test.startTest(); FjbLog.go('r1', 'later,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void faultExecuteDeliver() { FjbLog.begin(); FjbLog.plan('r1.finish', 'note'); Test.startTest(); FjbLog.go('r1', 'save,raise'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void faultExecuteLate() { FjbLog.begin(); FjbLog.plan('r1.finish', 'note'); Test.startTest(); FjbLog.go('r1', 'save,raise'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void faultExecuteFine() { FjbLog.begin(); FjbLog.plan('r1.finish', 'note'); Test.startTest(); FjbLog.go('r1', 'save,jobs,read'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void faultFinishSave() { FjbLog.begin(); FjbLog.plan('r1.finish', 'save,raise'); Test.startTest(); FjbLog.go('r1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void faultFinishMany() { FjbLog.begin(); FjbLog.plan('r1.finish', 'save,edit,drop,trig,raise'); Test.startTest(); FjbLog.go('r1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void faultFinishLater() { FjbLog.begin(); FjbLog.plan('r1.finish', 'later,raise'); Test.startTest(); FjbLog.go('r1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void faultFinishDeliver() { FjbLog.begin(); FjbLog.plan('r1.finish', 'save,raise'); Test.startTest(); FjbLog.go('r1', 'save'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void faultFinishLate() { FjbLog.begin(); FjbLog.plan('r1.finish', 'save,raise'); Test.startTest(); FjbLog.go('r1', 'save'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void faultFinishFine() { FjbLog.begin(); FjbLog.plan('r1.finish', 'save,jobs,read'); Test.startTest(); FjbLog.go('r1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void emptyFinishSave() { FjbLog.begin(); FjbLog.plan('z1.finish', 'save,raise'); Test.startTest(); FjbLog.go('z1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void emptyFinishMany() { FjbLog.begin(); FjbLog.plan('z1.finish', 'save,edit,drop,trig,raise'); Test.startTest(); FjbLog.go('z1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void emptyFinishLater() { FjbLog.begin(); FjbLog.plan('z1.finish', 'later,raise'); Test.startTest(); FjbLog.go('z1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void emptyFinishDeliver() { FjbLog.begin(); FjbLog.plan('z1.finish', 'save,raise'); Test.startTest(); FjbLog.go('z1', 'note'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void emptyFinishLate() { FjbLog.begin(); FjbLog.plan('z1.finish', 'save,raise'); Test.startTest(); FjbLog.go('z1', 'note'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void emptyFinishFine() { FjbLog.begin(); FjbLog.plan('z1.finish', 'save,jobs,read'); Test.startTest(); FjbLog.go('z1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void twoScopes() { FjbLog.begin(); FjbLog.plan('m1.finish', 'note'); Test.startTest(); FjbLog.go('m1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void twoScopesStart() { FjbLog.begin(); FjbLog.plan('m1.start', 'save'); Test.startTest(); FjbLog.go('m1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void twoScopesLate() { FjbLog.begin(); FjbLog.plan('m1.start', 'save'); Test.startTest(); FjbLog.go('m1', 'save'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void chainNoDepth() { FjbLog.begin(); FjbLog.plan('q5', 'save'); Test.startTest(); FjbLog.go('q1', 'save,go q5'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void schedBatch() { FjbLog.begin(); Test.startTest(); FjbLog.go('t1', 'save,raise'); FjbLog.stop(); FjbLog.tell(); }
}
