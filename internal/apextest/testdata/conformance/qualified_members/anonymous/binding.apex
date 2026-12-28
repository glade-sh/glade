RelayCaller caller = new RelayCaller();
System.debug('OBS|' + caller.instanceCall() + ',' + RelayCaller.staticCall() + ',' +
    RelayRoot.relayService.run() + ',' + RelayService.run() + ',' +
    caller.write() + ',' + RelayRoot.relayService.total + ',' + RelayService.total);
