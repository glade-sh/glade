
List<String> report = new List<String>();
for (String input : new List<String>{'<p>same</p>'}) {
    Blob first = Blob.toPdf(input);
    Blob control = first;
    Blob second = Blob.valueOf('receiver').toPdf(input);
    report.add(String.valueOf(first.size() == second.size()) + ',' +
        String.valueOf(first == second) + ',' +
        String.valueOf(EncodingUtil.convertToHex(first) == EncodingUtil.convertToHex(second)) + ',' +
        String.valueOf(EncodingUtil.convertToHex(first) == EncodingUtil.convertToHex(control)));
}
try {
    Blob.toPdf(null);
    report.add('accepted');
} catch (Exception e) {
    report.add(e.getTypeName() + '|' + e.getMessage());
}
System.assert(false, 'G2P_PDF|' + String.valueOf(Test.isRunningTest()) + '|' + String.join(report, ';'));
