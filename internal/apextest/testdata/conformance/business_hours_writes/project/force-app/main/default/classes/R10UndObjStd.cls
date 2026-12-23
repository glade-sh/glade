@IsTest private class R10UndObjStd { @IsTest static void run() { Map<String,Object> o; System.runAs(R10Bh.actor('Standard User')) { o=R10Bh.restoreObjects(); } R10Bh.done(o); } }
