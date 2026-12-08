public class PdfMergeCtl {
    public String getTextValue() { return 'A & B'; }
    public Boolean getTrueValue() { return true; }
    public Boolean getFalseValue() { return false; }
    public Integer getIntValue() { return 12345; }
    public Long getLongValue() { return 9876543210L; }
    public Decimal getDecimalValue() { return Decimal.valueOf('1234.500'); }
    public Double getDoubleValue() { return Double.valueOf('1234.500'); }
    public Date getDateValue() { return Date.newInstance(2025,2,3); }
    public Datetime getDatetimeValue() { return Datetime.newInstanceGMT(2025,2,3,12,34,56); }
    public String getNullValue() { return null; }
}
