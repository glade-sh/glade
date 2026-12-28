@IsTest private class SideEdgeTest {
    @IsTest static void createedgeb() { System.assert(false, 'ROWS\nCreateEdge b: ' + SideRows.edge('CreateEdge','b')); }
    @IsTest static void createedgebad() { System.assert(false, 'ROWS\nCreateEdge bad: ' + SideRows.edge('CreateEdge','bad')); }
    @IsTest static void createedgeboom() { System.assert(false, 'ROWS\nCreateEdge boom: ' + SideRows.edge('CreateEdge','boom')); }
    @IsTest static void updateedgeb() { System.assert(false, 'ROWS\nUpdateEdge b: ' + SideRows.edge('UpdateEdge','b')); }
    @IsTest static void updateedgebad() { System.assert(false, 'ROWS\nUpdateEdge bad: ' + SideRows.edge('UpdateEdge','bad')); }
    @IsTest static void updateedgeboom() { System.assert(false, 'ROWS\nUpdateEdge boom: ' + SideRows.edge('UpdateEdge','boom')); }
    @IsTest static void deleteedgeb() { System.assert(false, 'ROWS\nDeleteEdge b: ' + SideRows.edge('DeleteEdge','b')); }
    @IsTest static void deleteedgebad() { System.assert(false, 'ROWS\nDeleteEdge bad: ' + SideRows.edge('DeleteEdge','bad')); }
    @IsTest static void deleteedgeboom() { System.assert(false, 'ROWS\nDeleteEdge boom: ' + SideRows.edge('DeleteEdge','boom')); }
}
