@IsTest private class R4UpdAdm { @IsTest static void run() { User u=R4Bh.actor('System Administrator'); Map<String,Object> o; System.runAs(u) { o=R4Bh.writes(); } R4Bh.done(o); } }
