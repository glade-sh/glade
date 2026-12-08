String q; try { q = 'rows=' + Database.query('SELECT Id FROM OrderDeliveryMethod LIMIT 1').size(); } catch (Exception e) { q = e.getTypeName() + '|' + e.getMessage(); }
System.assert(false, 'OBS|describe=' + Schema.getGlobalDescribe().containsKey('OrderDeliveryMethod') + '|type=' + (Type.forName('Schema.OrderDeliveryMethod') != null) + '|query=' + q);
