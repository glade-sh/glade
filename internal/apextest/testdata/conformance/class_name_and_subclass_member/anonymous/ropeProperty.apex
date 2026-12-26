String rows = 'ROWS';
try {
    rows += '\ntie: ' + new RopeProperty().tie();
} catch (Exception e) {
    rows += '\ntie: ' + e.getTypeName() + ' ' + e.getMessage();
}
System.assert(false, rows);
