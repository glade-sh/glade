@IsTest private class R4DelStd { @IsTest static void run() { User u=R4Bh.actor('Standard User'); Map<String,Object> o; System.runAs(u) { o=R4Bh.removes(); } R4Bh.done(o); } }
