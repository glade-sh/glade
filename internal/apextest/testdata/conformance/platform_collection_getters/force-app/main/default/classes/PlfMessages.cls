public class PlfMessages {
    public static String run() { List<String> t = new List<String>(); ApexPages.addMessage(new ApexPages.Message(ApexPages.Severity.INFO, 'a')); List<ApexPages.Message> m = ApexPages.getMessages(); ApexPages.addMessage(new ApexPages.Message(ApexPages.Severity.INFO, 'b')); t.add('takenBeforeAdd=' + (m.size())); try { m.clear(); t.add('cleared=' + ApexPages.getMessages().size()); } catch (Exception e) { t.add('clear=' + e.getTypeName() + ' ' + e.getMessage()); } return String.join(t, ' '); }
}
