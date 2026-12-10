public class G67S_COMPOUND {
public virtual class Base {private final Integer value;  public Integer read(){return value;}}

public class Child extends Base {public Child(){value+=1;}}
public Integer observe(){return new Child().read();}}
