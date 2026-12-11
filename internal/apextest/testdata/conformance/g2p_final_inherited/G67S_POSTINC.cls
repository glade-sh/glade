public class G67S_POSTINC {
public virtual class Base {private final Integer value;  public Integer read(){return value;}}

public class Child extends Base {public Child(){value++;}}
public Integer observe(){return new Child().read();}}
