try { for (Integer i = 0; i < 101; i++) { Integer n = [SELECT COUNT() FROM Account]; } } finally { System.debug('finally ran'); throw new IllegalArgumentException('finally ran'); }
