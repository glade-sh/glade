public class G67S_BASEINIT {
public virtual class Base {private final Integer value; {value=1;} public Integer read(){return value;}}

public class Child extends Base {public Child(){value=7;}}
public Integer observe(){return new Child().read();}}
