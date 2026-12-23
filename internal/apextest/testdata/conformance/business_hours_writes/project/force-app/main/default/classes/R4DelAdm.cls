@IsTest private class R4DelAdm { @IsTest static void run() { User u=R4Bh.actor('System Administrator'); Map<String,Object> o; System.runAs(u) { o=R4Bh.removes(); } R4Bh.done(o); } }
