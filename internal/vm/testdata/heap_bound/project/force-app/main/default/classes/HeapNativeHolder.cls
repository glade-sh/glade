public class HeapNativeHolder {
    public HttpRequest req = new HttpRequest();
    public Messaging.SingleEmailMessage mail = new Messaging.SingleEmailMessage();
    public PageReference page = new PageReference('/home');
    public List<String> items = new List<String>();
    public Map<String, List<String>> groups = new Map<String, List<String>>();
    public Set<String> tags = new Set<String>();
    public Account acct = new Account(Name = 'a');
    public Dom.Document doc = new Dom.Document();
    public ApexPages.StandardController ctl;
    public static HttpRequest sreq = new HttpRequest();
    public static Map<String, String> scache = new Map<String, String>();
    public static List<Account> saccts = new List<Account>();
    public String prop { get; set; }
    public List<String> lazy { get { if (lazy == null) { lazy = new List<String>(); } return lazy; } set; }

    public void implicitNative(Integer i) {
        req.setBody(HeapHolder.mid(i).repeat(1 + Math.mod(i, 5)));
        req.setHeader('h' + i, HeapHolder.mid(i));
        mail.setSubject(HeapHolder.mid(i));
        mail.setPlainTextBody(HeapHolder.mid(i).repeat(1 + Math.mod(i, 7)));
        mail.setToAddresses(new List<String>{ 'a' + i + '@example.com' });
        page.getParameters().put('p' + i, HeapHolder.mid(i));
    }
    public void explicitNative(Integer i) {
        this.req.setBody(HeapHolder.mid(i).repeat(2 + Math.mod(i, 5)));
        this.mail.setHtmlBody(HeapHolder.mid(i).repeat(1 + Math.mod(i, 3)));
        this.page.getHeaders().put('p' + i, HeapHolder.mid(i));
    }
    public void implicitCollections(Integer i) {
        items.add(HeapHolder.mid(i));
        tags.add('t' + i);
        if (!groups.containsKey('g')) { groups.put('g', new List<String>()); }
        groups.get('g').add(HeapHolder.mid(i));
        acct.Description = HeapHolder.mid(i).repeat(1 + Math.mod(i, 4));
        acct.put('Site', HeapHolder.mid(i));
        lazy.add(HeapHolder.mid(i));
        prop = HeapHolder.mid(i).repeat(1 + Math.mod(i, 6));
    }
    public void explicitCollections(Integer i) {
        this.items.add(HeapHolder.mid(i));
        this.tags.addAll(this.items);
        this.groups.put('k' + i, this.items.clone());
        this.acct.Name = HeapHolder.mid(i);
        this.lazy.add(HeapHolder.mid(i));
    }
    public void staticsFromInstance(Integer i) {
        sreq.setBody(HeapHolder.mid(i).repeat(1 + Math.mod(i, 5)));
        scache.put('k' + i, HeapHolder.mid(i));
        saccts.add(new Account(Name = HeapHolder.mid(i)));
        HeapNativeHolder.scache.put('q' + i, HeapHolder.mid(i));
        HeapHolder.cache.add(HeapHolder.mid(i));
    }
    public static void staticsFromStatic(Integer i) {
        sreq.setHeader('k' + i, HeapHolder.mid(i));
        scache.put('s' + i, HeapHolder.mid(i));
        saccts.add(new Account(Name = 'n' + i));
        saccts[0].Description = HeapHolder.mid(i).repeat(1 + Math.mod(i, 4));
        HeapNativeHolder.sreq.setBody(HeapHolder.mid(i).repeat(1 + Math.mod(i, 3)));
    }
    public void xml(Integer i) {
        if (doc.getRootElement() == null) { doc.createRootElement('r', null, null); }
        doc.getRootElement().addChildElement('c' + i, null, null).addTextNode(HeapHolder.mid(i));
    }
    public String controller(Integer i) {
        if (ctl == null) { ctl = new ApexPages.StandardController(acct); }
        Account rec = (Account) ctl.getRecord();
        rec.Description = HeapHolder.mid(i).repeat(1 + Math.mod(i, 4));
        PageReference saved = ctl.save();
        saved.getParameters().put('k' + i, HeapHolder.mid(i));
        page = saved;
        return rec.Name;
    }
    public class Nested {
        public List<String> own = new List<String>();
        public HttpRequest mine = new HttpRequest();
        public void grow(Integer i) {
            own.add(HeapHolder.mid(i));
            mine.setBody(HeapHolder.mid(i).repeat(1 + Math.mod(i, 5)));
            scache.put('i' + i, HeapHolder.mid(i));
            sreq.setBody(HeapHolder.mid(i).repeat(2 + Math.mod(i, 5)));
        }
    }
}
