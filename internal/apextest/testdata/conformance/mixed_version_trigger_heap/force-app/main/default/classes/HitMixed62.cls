@IsTest private class HitMixed62 {
    @IsTest static void mixed1none() {
        System.assert(false,((Callable)Type.forName('HitCaller62').newInstance()).call('run',new Map<String,Object>{'n'=>1,'text'=>'none'}));
    }
    @IsTest static void mixed1own() {
        System.assert(false,((Callable)Type.forName('HitCaller62').newInstance()).call('run',new Map<String,Object>{'n'=>1,'text'=>'own'}));
    }
    @IsTest static void mixed200none() {
        System.assert(false,((Callable)Type.forName('HitCaller62').newInstance()).call('run',new Map<String,Object>{'n'=>200,'text'=>'none'}));
    }
    @IsTest static void mixed200own() {
        System.assert(false,((Callable)Type.forName('HitCaller62').newInstance()).call('run',new Map<String,Object>{'n'=>200,'text'=>'own'}));
    }
    @IsTest static void control() {
        Callable c=(Callable)Type.forName('HitCaller62').newInstance();
        String result=(String)c.call('run',new Map<String,Object>{'n'=>1,'text'=>'none'});
        System.assertEquals(2,HitSeen.figures.size());
        System.assertEquals(1,[SELECT count() FROM Account WHERE Name='row 0' WITH SYSTEM_MODE]);
    }
}

