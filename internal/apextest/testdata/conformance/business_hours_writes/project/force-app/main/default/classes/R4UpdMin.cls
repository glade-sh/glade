@IsTest private class R4UpdMin { @IsTest static void run() { User u=R4Bh.actor('Minimum Access - Salesforce'); Map<String,Object> o; System.runAs(u) { o=R4Bh.writes(); } R4Bh.done(o); } }
