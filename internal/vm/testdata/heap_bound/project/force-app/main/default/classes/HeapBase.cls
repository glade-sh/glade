public virtual class HeapBase {
    protected List<String> log = new List<String>();
    protected HttpRequest baseReq = new HttpRequest();
    public virtual void note(String s) { log.add(s); baseReq.setBody(s + s); }
}
