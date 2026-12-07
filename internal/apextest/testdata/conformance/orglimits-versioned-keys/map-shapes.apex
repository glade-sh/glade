Map<String,OrgLimit> m=OrgLimits.getMap(); Set<String> k=m.keySet();
System.assert(false,'OBS|'+JSON.serialize(new List<Object>{m.size(),k.size(),OrgLimits.getMap().keySet().size(),m.containsKey('DailyFunctionsApiCallLimit'),m.containsKey('DailyAsyncApexTests'),m.containsKey('PlatformEventTriggersWithParallelProcessing')}));
