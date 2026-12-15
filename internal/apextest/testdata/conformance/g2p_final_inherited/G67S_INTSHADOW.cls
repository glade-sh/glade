public class G67S_INTSHADOW {
public virtual class Base {private final Integer value;  public Integer read(){return value;}}
public class Integer {}
public class Child extends Base {public Child(){value=7;}}
public Integer observe(){return new Child().read();}}
