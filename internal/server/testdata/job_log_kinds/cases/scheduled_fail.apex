System.debug('LG|caller'); Datetime t = Datetime.now().addSeconds(40); System.schedule('LgTwo' + t.getTime(), t.format('s m H d M \'?\' yyyy'), new LgSched('fail'));
