@IsTest public class CLASS {
    static void inspect() {
        Decimal units = 4.25;
        commercepayments.CaptureRequest request = new commercepayments.CaptureRequest(units,(String)null);
    }
    @IsTest static void runProbe() { inspect(); }
}
