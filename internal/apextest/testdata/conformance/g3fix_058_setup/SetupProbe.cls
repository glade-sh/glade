@isTest private class SetupProbe {
    static String setupInsert058(SObject row) {
        try {
            Database.SaveResult result = Database.insert(row, false);
            if (result.isSuccess()) return 'inserted';
            Database.Error failure = result.getErrors()[0];
            return String.valueOf(failure.getStatusCode()) + '/' + failure.getMessage() + '/' + String.join(failure.getFields(), ',');
        } catch (Exception e) {
            return e.getTypeName() + '/' + e.getMessage();
        }
    }

    @isTest static void runSetup() {
        Map<String,Schema.SObjectType> types = Schema.getGlobalDescribe();
        Account a = new Account(Name='Setup control');
        insert a;
        Task activity = new Task(Subject='Setup control', Status='Not Started', Priority='Normal');
        insert activity;
        for (String name : new List<String>{'AlternativePaymentMethod','CardPaymentMethod','DigitalWallet'}) {
            Schema.SObjectType kind = types.get(name);
            for (String mode : new List<String>{'External','Salesforce','default'}) {
                String outcome = 'unavailable';
                if (kind != null) {
                    try {
                        SObject row = kind.newSObject(null,true);
                        row.put('AccountId',a.Id);
                        row.put('Status','Active');
                        if (mode != 'default') row.put('ProcessingMode',mode);
                        outcome = setupInsert058(row);
                    } catch (Exception e) { outcome = e.getTypeName() + '/' + e.getMessage(); }
                }
                System.debug('SETUP058|' + name + '/' + mode + '|' + JSON.serialize(outcome));
            }
        }
        for (Boolean hasActivity : new List<Boolean>{false,true}) {
            EmailMessage mail = new EmailMessage(Subject='Setup control',Status='3',TextBody='Body');
            if (hasActivity) mail.put('ActivityId',activity.Id);
            System.debug('SETUP058|email/' + hasActivity + '|' + JSON.serialize(setupInsert058(mail)));
        }
        for (String name : new List<String>{'Announcement','PrivacyPolicyDefinition','Account'}) {
            String outcome = 'unavailable';
            Schema.SObjectType kind = types.get(name);
            if (kind != null) {
                try {
                    SObject row = kind.newSObject(null,true);
                    if (name == 'Account') row.put('Name','Accepted parent control');
                    outcome = setupInsert058(row);
                } catch (Exception e) { outcome = e.getTypeName() + '/' + e.getMessage(); }
            }
            System.debug('SETUP058|parent/' + name + '|' + JSON.serialize(outcome));
        }

        for (String postType : new List<String>{'TextPost','AdvancedTextPost'}) {
            String outcome;
            try {
                CollaborationGroup grp = new CollaborationGroup(Name='Parent control '+postType, CollaborationType='Public');
                insert grp;
                FeedItem post = new FeedItem(ParentId=grp.Id, Body='Parent control', Type=postType);
                insert post;
                Announcement notice = new Announcement(FeedItemId=post.Id, ExpirationDate=System.now().addDays(7));
                outcome = setupInsert058(notice);
            } catch (Exception e) {
                outcome = e.getTypeName() + '/' + e.getMessage();
            }
            System.debug('SETUP058|announcement/'+postType+'|'+JSON.serialize(outcome));
        }
    }
}
