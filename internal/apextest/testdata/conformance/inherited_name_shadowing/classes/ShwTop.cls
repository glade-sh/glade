public virtual class ShwTop {
  public String pubInst = 'top.inst';
  protected String proInst = 'top.pro';
  private String priInst = 'top.pri';
  public String pubProp { get; set; }
  public static String pubStat = 'top.stat';
  private static String priStat = 'top.pristat';
  public static final String PCON = 'top.con';
  public String got;
  public ShwTop() { pubProp = 'top.prop'; got = 'none'; }
  public ShwTop(String s) { pubProp = 'top.prop'; got = s; }
  public String all() { return pubInst + ',' + proInst + ',' + priInst + ',' + pubProp + ',' + pubStat + ',' + priStat + ',' + PCON; }
}
