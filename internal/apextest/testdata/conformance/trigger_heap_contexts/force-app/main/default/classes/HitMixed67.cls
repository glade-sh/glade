@IsTest private class HitMixed67 {
    @IsTest static void mixed1none() {
        System.assert(false,((Callable)Type.forName('HitCaller67').newInstance()).call('run',new Map<String,Object>{'n'=>1,'text'=>'none'}));
    }
    @IsTest static void mixed1own() {
        System.assert(false,((Callable)Type.forName('HitCaller67').newInstance()).call('run',new Map<String,Object>{'n'=>1,'text'=>'own'}));
    }
    @IsTest static void mixed200none() {
        System.assert(false,((Callable)Type.forName('HitCaller67').newInstance()).call('run',new Map<String,Object>{'n'=>200,'text'=>'none'}));
    }
    @IsTest static void mixed200own() {
        System.assert(false,((Callable)Type.forName('HitCaller67').newInstance()).call('run',new Map<String,Object>{'n'=>200,'text'=>'own'}));
    }
    @IsTest static void control() {
        System.assertNotEquals(null,Type.forName('HitCaller67'));
    }
}
