String rows = 'ROWS';
try {
    rows += '\ntie: ' + new RopeField().tie();
} catch (Exception e) {
    rows += '\ntie: ' + e.getTypeName() + ' ' + e.getMessage();
}
System.assert(false, rows);
