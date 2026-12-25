public class PlfCurrentPage {
    public static String run() { List<String> t = new List<String>(); PageReference page = new PageReference('/apex/none?a=1'); Test.setCurrentPage(page); Map<String, String> p = ApexPages.currentPage().getParameters(); page.getParameters().put('b', '2'); ApexPages.currentPage().getParameters().put('c', '3'); t.add('taken=' + (p.size())); t.add('own=' + (page.getParameters().size())); t.add('current=' + (ApexPages.currentPage().getParameters().size())); t.add('samePage=' + (ApexPages.currentPage() === page)); return String.join(t, ' '); }
}
