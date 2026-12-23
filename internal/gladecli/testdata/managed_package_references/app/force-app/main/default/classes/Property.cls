public class Property {
  public List<String> nslib { get; set { nslib = value; System.debug(nslib.size()); } }
  public Integer total { get { return this.nslib.size() + nslib.size(); } }
}
