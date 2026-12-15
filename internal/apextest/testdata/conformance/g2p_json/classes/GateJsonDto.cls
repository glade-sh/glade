public class GateJsonDto {
    public Integer seed;
    public Integer computed { get { return seed == null ? -1 : seed + 1; } }
    public String caption { get { return caption == null ? 'default' : caption; } }
    public Boolean enabled { get; }
    public Datetime stamp;
}
