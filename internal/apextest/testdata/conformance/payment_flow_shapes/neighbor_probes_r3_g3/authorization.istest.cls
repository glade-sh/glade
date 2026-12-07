@IsTest public class CLASS {
    static void inspect() {
        Decimal units = 4.25;
        commercepayments.AuthorizationRequest request = new commercepayments.AuthorizationRequest(units);
    }
    @IsTest static void runProbe() { inspect(); }
}
