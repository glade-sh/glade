public class G67S_NULLTHEN7 {
public virtual class Base {private final Integer value;  public Integer read(){return value;}}

public class Child extends Base {public Child(){value=null; value=7;}}
public Integer observe(){return new Child().read();}}
