public virtual class ShwBoxTop {
  public ShwBox box = new ShwBox('top');
  protected ShwBox proBox = new ShwBox('toppro');
  private ShwBox priBox = new ShwBox('toppri');
  public ShwBox propBox { get; set; }
  public List<String> many = new List<String>{ 'top' };
  public static ShwBox stBox = new ShwBox('topst');
  public String got;
  public ShwBoxTop() { propBox = new ShwBox('topprop'); }
  public ShwBoxTop(String s) { propBox = new ShwBox('topprop'); got = s; }
  public String all() { return box.v + ',' + proBox.v + ',' + priBox.v + ',' + propBox.v + ',' + many + ',' + stBox.v; }
}
