public class G67S_NOWRITE {
public virtual class Base {private final Integer value;  public Integer read(){return value;}}

public class Child extends Base {public Child(){}}
public Integer observe(){return new Child().read();}}
