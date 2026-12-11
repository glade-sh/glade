public class G67S_ANCESTOR {
public virtual class Grand {public Grand(){}}
public virtual class Base extends Grand {private final Integer value; public Integer read(){return value;}}
public class Child extends Base {public Child(){value=7;}}
public Integer observe(){return new Child().read();}}
