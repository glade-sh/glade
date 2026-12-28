@IsTest private class RegexCostTest {
 private class Job implements Queueable {
  public void execute(QueueableContext ctx) { measure(); }
 }
 @IsTest static void inJob() { Test.startTest(); System.enqueueJob(new Job()); Test.stopTest(); }
 @IsTest static void direct() { measure(); }
 static void measure() {
  Integer base=Limits.getHeapSize();
  Integer control=Limits.getHeapSize();
  Pattern p=Pattern.compile('a');
  Integer one=Limits.getHeapSize();
  Matcher m=p.matcher('a');
  Integer two=Limits.getHeapSize();
  m.matches();
  Integer three=Limits.getHeapSize();
  m.reset();
  Integer four=Limits.getHeapSize();
  Matcher n=p.matcher('another string');
  Integer five=Limits.getHeapSize();
  Pattern q=Pattern.compile('(abcdef)+');
  Integer six=Limits.getHeapSize();
  Matcher o=q.matcher('abcdefabcdef');
  Integer seven=Limits.getHeapSize();
  Pattern.matches('a','a');
  Integer eight=Limits.getHeapSize();
  Pattern.matches('a','a');
  Integer nine=Limits.getHeapSize();
  System.assert(false,'OBS|'+base+','+control+','+one+','+two+','+three+','+four+','+five+','+six+','+seven+','+eight+','+nine);
 }
}
