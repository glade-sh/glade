@IsTest private class R4UpdStd { @IsTest static void run() { User u=R4Bh.actor('Standard User'); Map<String,Object> o; System.runAs(u) { o=R4Bh.writes(); } R4Bh.done(o); } }
