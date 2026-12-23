public class UqvBase {
    public virtual class Factory {
        private List<SObjectType> m_objectTypes;
        private UqvX m_mockUow;
        private Integer onlyBase;
        public Factory(List<SObjectType> t) { m_objectTypes = t; }
    }
}
