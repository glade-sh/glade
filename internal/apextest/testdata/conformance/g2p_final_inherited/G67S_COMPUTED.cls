public class G67S_COMPUTED {
public virtual class Base {private final Integer value;  public Integer read(){return value;}}

public class Child extends Base {public Child(){value=3+4;}}
public Integer observe(){return new Child().read();}}
