public class NestedDtoProbe {
    public virtual class BaseDTO {}
    public class ChildDTO extends BaseDTO {}
    public class MissingDTO {}
    public class ContainerDTO {
        public ChildDTO child;
        public List<ChildDTO> children;
    }
    public static String badCast(Object value) {
        try {
            MissingDTO ignored = (MissingDTO)value;
            return 'cast succeeded';
        } catch (TypeException error) {
            return error.getMessage();
        }
    }
    public static List<String> observations() {
        BaseDTO widened = new ChildDTO();
        ContainerDTO decoded = (ContainerDTO)JSON.deserialize('{"child":{},"children":[{}]}', ContainerDTO.class);
        List<Object> broadList = new List<ChildDTO>();
        broadList.add(new ChildDTO());
        List<Object> broadDto = new List<TopLevelDto>();
        List<Object> broadString = new List<String>();
        List<Object> objectList = new List<Object>();
        List<Object> listOfLists = new List<List<String>>();
        List<BaseDTO> broadBase = new List<ChildDTO>();
        List<Object> emptyNested = new List<ChildDTO>();
        return new List<String>{
            badCast(widened),
            badCast(decoded.child),
            badCast(decoded.children[0]),
            badCast(broadList),
            badCast(emptyNested),
            badCast(broadDto),
            badCast(broadString),
            badCast(objectList),
            badCast(listOfLists),
            badCast(broadBase),
            badCast(new Account())
        };
    }
}
