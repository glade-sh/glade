System.assert(false,'ROWS\nliteral: '+SaveGrouping.probe('literal',false,1,true)+
    '\nsame: '+SaveGrouping.probe('copy',true,1,true)+
    '\ndifferent: '+SaveGrouping.probe('copy',false,1,true)+
    '\nmany: '+SaveGrouping.probe('copy',false,200,true));
