public class G67S_LOOP2 {
public virtual class Base {private final Integer value;  public Integer read(){return value;}}

public class Child extends Base {public Child(){for(Integer i=0;i<2;i++){value=7;}}}
public Integer observe(){return new Child().read();}}
