@IsTest private class R8MStd { @IsTest static void run() { User u=R8Bh.actor('Standard User'); Map<String,Object> o; System.runAs(u) { o=R8Bh.all(); } R8Bh.done(o); } }
