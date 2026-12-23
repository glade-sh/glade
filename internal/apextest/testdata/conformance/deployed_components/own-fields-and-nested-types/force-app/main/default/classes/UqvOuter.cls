public class UqvOuter {
    private String m_mockUow;
    private Integer M_OBJECTTYPES;
    private Integer onlyBase;
    public class Some {}
    public class A extends UqvBase.Factory {
        private List<SObjectType> m_objectTypes;
        private Some m_mockUow;
        public A(List<SObjectType> t) { super(t); m_objectTypes = t.clone(); }
        void setMock(Some m) { m_mockUow = m; M_MOCKUOW = m; this.m_MockUow = m; }
        Some mock() { return m_mockuow; }
    }
}
