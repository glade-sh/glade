Integer units = 4;
Double fraction = (Double)1.5;
Decimal money = 1.5;
commercepayments.CaptureRequest request = new commercepayments.CaptureRequest(units + 3, 'pay-' + String.valueOf(units));
