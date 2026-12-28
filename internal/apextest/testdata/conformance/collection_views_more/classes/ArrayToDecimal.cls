@IsTest private class ArrayToDecimal {
    @IsTest static void control() {
        List<Decimal> src=new List<Decimal>{null};
        Object ref=src;
        System.assertEquals(1,((List<Decimal>)ref).size());
    }
    @IsTest static void jsonEmpty() {
        String observed;
        try {
            List<Decimal> dest=(List<Decimal>)JSON.deserializeUntyped('[]');
            observed='size='+dest.size();
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void apexEmpty() {
        String observed;
        try {
            List<Decimal> dest=(List<Decimal>)new List<Object>{};
            observed='size='+dest.size();
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void jsonBool() {
        String observed;
        try {
            List<Decimal> dest=(List<Decimal>)JSON.deserializeUntyped('[true]');
            observed='size='+dest.size();
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void apexBool() {
        String observed;
        try {
            List<Decimal> dest=(List<Decimal>)new List<Object>{true};
            observed='size='+dest.size();
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void jsonInt() {
        String observed;
        try {
            List<Decimal> dest=(List<Decimal>)JSON.deserializeUntyped('[1]');
            observed='size='+dest.size();
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void apexInt() {
        String observed;
        try {
            List<Decimal> dest=(List<Decimal>)new List<Object>{1};
            observed='size='+dest.size();
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void jsonFraction() {
        String observed;
        try {
            List<Decimal> dest=(List<Decimal>)JSON.deserializeUntyped('[1.5]');
            observed='size='+dest.size();
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void apexFraction() {
        String observed;
        try {
            List<Decimal> dest=(List<Decimal>)new List<Object>{1.5};
            observed='size='+dest.size();
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void jsonLarge() {
        String observed;
        try {
            List<Decimal> dest=(List<Decimal>)JSON.deserializeUntyped('[4294967296]');
            observed='size='+dest.size();
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void apexLarge() {
        String observed;
        try {
            List<Decimal> dest=(List<Decimal>)new List<Object>{4294967296L};
            observed='size='+dest.size();
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void jsonText() {
        String observed;
        try {
            List<Decimal> dest=(List<Decimal>)JSON.deserializeUntyped('["word"]');
            observed='size='+dest.size();
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void apexText() {
        String observed;
        try {
            List<Decimal> dest=(List<Decimal>)new List<Object>{'word'};
            observed='size='+dest.size();
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void jsonNull() {
        String observed;
        try {
            List<Decimal> dest=(List<Decimal>)JSON.deserializeUntyped('[null]');
            observed='size='+dest.size();
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void apexNull() {
        String observed;
        try {
            List<Decimal> dest=(List<Decimal>)new List<Object>{null};
            observed='size='+dest.size();
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void jsonMixed() {
        String observed;
        try {
            List<Decimal> dest=(List<Decimal>)JSON.deserializeUntyped('[true,1,1.5,4294967296,"word",null]');
            observed='size='+dest.size();
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
    @IsTest static void apexMixed() {
        String observed;
        try {
            List<Decimal> dest=(List<Decimal>)new List<Object>{true,1,1.5,4294967296L,'word',null};
            observed='size='+dest.size();
        } catch(Exception e) {
            observed=e.getTypeName()+': '+e.getMessage();
        }
        System.assert(false,observed);
    }
}
