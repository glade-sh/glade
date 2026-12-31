Integer t=Limits.getCpuTime(); while(Limits.getCpuTime()-t<30){} System.debug('LG|caller'); System.enqueueJob(new LgQueue());
