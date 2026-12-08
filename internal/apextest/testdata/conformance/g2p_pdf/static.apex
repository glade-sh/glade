
List<String> report = new List<String>();
for (String input : new List<String>{'<p>same</p>','','<div>Page one</div><div style="page-break-before:always">Page two</div>'}) {
    Blob first = Blob.toPdf(input);
    Blob control = first;
    Blob second = Blob.toPdf(input);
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
