public class EmailTxPrecedence {
    public static Map<String,Object> run() {
        Map<String,Object> observed = new Map<String,Object>();
        for (String style : new List<String>{'subject','parent','address','invalidThenGood','goodThenInvalid'}) {
            EmailMessage good = new EmailMessage(Subject='good', Status='3', ToAddress='good@example.invalid');
            EmailMessage bad = good.clone();
            bad.ToIds = new List<String>{String.valueOf(UserInfo.getUserId())};
            if (style=='subject') bad.Subject = 'x'.repeat(3001);
            if (style=='parent') bad.ParentId = '500000000000001';
            if (style=='address') bad.ToAddress = 'a'.repeat(256);
            EmailMessage invalid = good.clone();
            invalid.ParentId='500000000000001';
            List<EmailMessage> rows = new List<EmailMessage>{good,bad};
            if (style=='invalidThenGood') rows.add(0,invalid);
            if (style=='goodThenInvalid') rows.add(invalid);
            List<Object> values = new List<Object>();
            for (Database.SaveResult r: Database.insert(rows,false)) {
                if (r.isSuccess()) values.add(new List<String>{'OK'});
                else values.add(new List<Object>{String.valueOf(r.getErrors()[0].getStatusCode()),r.getErrors()[0].getFields()});
            }
            observed.put(style,values);
        }
        return observed;
    }
}
