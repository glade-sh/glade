public virtual class TsgInst {
  public String lone;
  public String lit = 'I';
  public Integer cnt = 20;
  public String copy = 'f:' + lone;
  public String block;
  public String ctor;
  public String auto { get; set; }
  public String calc { get { return 'g:' + lone + lit; } set { lone = value + '/' + lit; } }
  { block = 'b:' + lone + lit; }
  public TsgInst() { ctor = 'k:' + lone + lit; }
  public TsgInst(String lit) { ctor = 'q:' + lone + lit + this.lit; }
  public String all() { return copy + '|' + block + '|' + ctor + '|' + lone + lit + cnt; }
  public String getAuto() { return 'auto=' + auto; }
  public String write() { lone = 'W'; lit += 'w'; cnt++; return lone + lit + cnt; }
  public override String toString() { return 'str:' + lone + lit; }
}
