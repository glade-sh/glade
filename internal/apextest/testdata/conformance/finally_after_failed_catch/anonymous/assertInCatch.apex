try { FinRun.fail('first'); } catch (Exception e) { System.assert(false, 'assert in catch'); } finally { System.debug('finally ran'); throw new IllegalArgumentException('finally ran'); }
