trigger TmdCaughtIn on Account (before insert) {
  if (Trigger.new[0].Name != 'caughtIn') return;
  
  String boom() {
    try {
      String s;
      return s.toUpperCase();
    } catch (NullPointerException e) {
      return e.getMessage() + '|' + e.getLineNumber() + '|' + e.getStackTraceString();
    } finally {
      Trigger.new[0].Site = 'fin';
    }
  }
  Trigger.new[0].Description = boom() + Trigger.new[0].Site;
}
