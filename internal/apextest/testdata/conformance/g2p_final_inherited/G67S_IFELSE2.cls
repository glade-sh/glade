public class G67S_IFELSE2 {
public virtual class Base {private final Integer value;  public Integer read(){return value;}}

public class Child extends Base {public Child(){Boolean b=false; if(b){value=7;}else{value=8;}}}
public Integer observe(){return new Child().read();}}
