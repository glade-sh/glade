@IsTest private class R5WStd { @IsTest static void run() { User u=R5Bh.actor('Standard User'); Map<String,Object> o; System.runAs(u) { o=R5Bh.all(); } R5Bh.done(o); } }
