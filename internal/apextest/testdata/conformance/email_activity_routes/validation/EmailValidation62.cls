public class EmailValidation62 {
    public static String observe(Boolean viaTrigger, Boolean contact) {
        String subject = 'G3V62 ' + (viaTrigger ? 'trigger ' : 'direct ') + (contact ? 'contact' : 'long');
        if (!contact) {
            subject = subject.rightPad(250, 'x');
        }
        Account parent = new Account(Name='Parent');
        insert parent;
        Id related = parent.Id;
        if (contact) {
            Contact person = new Contact(LastName='Person');
            insert person;
            related = person.Id;
        }
        String status = 'ok';
        try {
            if (viaTrigger) {
                insert new Account(Name='G3VRun62', Description=subject, Website=UserInfo.getUserEmail(), AccountNumber=String.valueOf(related));
            } else {
                Flow.Interview interview = Flow.Interview.createInterview('G3VEmail62', new Map<String,Object>{
                    'Address'=>UserInfo.getUserEmail(), 'Body'=>'Flow body', 'Subject'=>subject, 'RelatedId'=>related
                });
                interview.start();
            }
        } catch(Exception issue) {
            status = issue.getTypeName();
        }
        String taskPattern = 'Email: ' + subject.left(32) + '%';
        List<Task> tasks = [SELECT WhoId,WhatId,Subject FROM Task WHERE Subject LIKE :taskPattern];
        List<EmailMessage> emails = [SELECT Subject,RelatedToId,ActivityId,Status FROM EmailMessage WHERE Subject=:subject];
        String answer = status + '|' + tasks.size() + '|' + emails.size();
        if(tasks.size()==1) {
            Task t=tasks[0];
            answer += '|' + t.Subject.length() + '|' + (t.Subject==('Email: '+subject).left(252)+'...')
              + '|' + (t.WhoId==related) + '|' + (t.WhatId==related) + '|' + (t.WhoId==null) + '|' + (t.WhatId==null);
        }
        if(emails.size()==1) {
            EmailMessage m=emails[0];
            answer += '|' + m.Status + '|' + (m.RelatedToId==related) + '|' + (m.ActivityId!=null && tasks.size()==1 && m.ActivityId==tasks[0].Id);
        }
        return answer;
    }
}
