public without sharing class SaveChecks {
    public static String events = '';
    public static Boolean refuse = false;
    public static String start(String name, String needle, Boolean action) {
        events = '';
        String answer;
        try {
            if (action) {
                Invocable.Action call = Invocable.Action.createCustomAction('flow',name);
                call.setInvocationParameter('needle',needle);
                Invocable.Action.Result r = call.invoke()[0];
                if (r.isSuccess()) answer = 'ok ' + r.getOutputParameters().get('detail');
                else answer = r.getErrors()[0].getCode() + ' ' + r.getErrors()[0].getMessage();
            } else {
                Flow.Interview i = Flow.Interview.createInterview(name,new Map<String,Object>{'needle'=>needle});
                i.start();
                answer = 'done ' + i.getVariableValue('detail');
            }
        } catch (Exception e) {
            answer = e.getTypeName() + ' ' + e.getMessage();
        }
        return answer.replace('\n','|') + ' events ' + events;
    }
    public static String observe(String op, Boolean action, Boolean reject) {
        String rows = '';
        for (String prefix : new List<String>{'Try','RelayTry','Handle','RelayHandle'}) {
            String name = prefix + op;
            Account a = new Account(Name=name);
            if (op != 'Create') insert a;
            refuse = reject;
            String answer = start(name,name,action);
            refuse = false;
            if (a.Id != null) answer = answer.replace(String.valueOf(a.Id),'[row]');
            List<Account> saved = [SELECT Description FROM Account WHERE Name=:name];
            rows += '\n' + name + ': ' + answer + ' remaining ' + saved.size();
            if (!saved.isEmpty()) rows += ' value ' + saved[0].Description;
        }
        return rows;
    }
}
