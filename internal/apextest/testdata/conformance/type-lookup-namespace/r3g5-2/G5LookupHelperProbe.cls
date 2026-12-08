global class G5LookupHelperProbe {
    global class Zircon {
        global Zircon() {}
    }
    public static String observe(String testType) {
        return 'ownGlobal=' + (Type.forName('MissingCitrine', 'G5LookupHelperProbe.Zircon') != null)
            + ',otherPublic=' + (Type.forName('MissingCitrine', testType) != null);
    }
}
