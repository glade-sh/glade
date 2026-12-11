public class G67S_TWOWRITES {
public virtual class Base {private final Integer value;  public Integer read(){return value;}}

public class Child extends Base {public Child(){value=7; value=8;}}
public Integer observe(){return new Child().read();}}
